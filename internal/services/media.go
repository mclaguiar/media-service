package services

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"io"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"media-service/internal/config"
	"media-service/internal/domain"
	"media-service/internal/storage"
	"media-service/internal/utils"
)

const (
	maxUploadItems = 10
	maxUpdateItems = 5
)

var (
	ErrTooManyUploadItems = errors.New("limite de 10 mídias por requisição")
	ErrTooManyUpdateItems = errors.New("limite de 5 mídias por requisição")
	ErrInvalidMediaType   = errors.New("tipo de mídia inválido: apenas 'image'")
	ErrEmptyFile          = errors.New("arquivo obrigatório")
	ErrMetadataNotFound   = errors.New("metadata não encontrada")
)

// MediaService orchestrates media upload/update/delete for any entity.
type MediaService struct {
	storage        storage.Storage
	imageProcessor *ImageProcessor
	config         *config.Config
}

func NewMediaService(storage storage.Storage, cfg *config.Config) *MediaService {
	imageProcessor := NewImageProcessor(storage, cfg)
	return &MediaService{
		storage:        storage,
		imageProcessor: imageProcessor,
		config:         cfg,
	}
}

type UploadMediaInput struct {
	TenantID string // ID do tenant (extraído do JWT)
	Entity   string // product, sku, banner, etc.
	EntityID string // ID da entidade (pode ser numérico ou alfanumérico)
	Items    []domain.MediaUploadItem
}

type UpdateMediaInput struct {
	TenantID string // ID do tenant (extraído do JWT)
	Entity   string // product, sku, banner, etc.
	EntityID string // ID da entidade (pode ser numérico ou alfanumérico)
	Items    []domain.MediaUpdateItem
}

// processUploadItem processa um único item de upload (reutilizado por UploadMedia e UpsertMedia)
func (s *MediaService) processUploadItem(
	tenantID string,
	entity string,
	entityID string,
	item domain.MediaUploadItem,
	order int,
) (*domain.MediaMetadata, error) {
	if item.Type != domain.MediaTypeImage {
		return nil, ErrInvalidMediaType
	}
	if item.FileHeader == nil {
		return nil, ErrEmptyFile
	}

	file, err := item.FileHeader.Open()
	if err != nil {
		return nil, fmt.Errorf("erro ao abrir arquivo: %w", err)
	}
	defer file.Close()

	// Ler o arquivo em memória para poder reutilizá-lo
	fileData, err := io.ReadAll(file)
	if err != nil {
		return nil, fmt.Errorf("erro ao ler arquivo: %w", err)
	}

	// Verificar se há transformações configuradas para esta entidade (thread-safe)
	hasTransformations := s.config.HasTransformations(entity)

	var fileKey string
	var processedResult *ProcessedImageResult
	var uploadOpts *storage.UploadOptions

	if hasTransformations {
		// Processar imagem com transformações
		processedResult, err = s.imageProcessor.ProcessImage(
			tenantID,
			entity,
			entityID,
			item.FileHeader.Filename,
			bytes.NewReader(fileData),
		)
		if err != nil {
			return nil, fmt.Errorf("erro ao processar imagem: %w", err)
		}
		fileKey = processedResult.OriginalKey
		// Criar tags mesmo com transformações para incluir no metadata
		uploadOpts = s.buildUploadOptions(tenantID, entity, entityID, item, order)
	} else {
		// Sem transformações, fazer upload direto
		fileKey = s.buildStorageKey(tenantID, entity, entityID, item.FileHeader.Filename, false)

		// Obter dimensões da imagem mesmo sem transformações
		img, _, err := image.Decode(bytes.NewReader(fileData))
		var originalWidth, originalHeight int
		if err == nil {
			bounds := img.Bounds()
			originalWidth = bounds.Dx()
			originalHeight = bounds.Dy()
		}

		// Criar tags e metadados a partir das propriedades
		uploadOpts = s.buildUploadOptions(tenantID, entity, entityID, item, order)
		// Adicionar dimensões aos metadados
		if originalWidth > 0 && originalHeight > 0 {
			uploadOpts.Metadata["width"] = strconv.Itoa(originalWidth)
			uploadOpts.Metadata["height"] = strconv.Itoa(originalHeight)
			uploadOpts.Tags["Width"] = strconv.Itoa(originalWidth)
			uploadOpts.Tags["Height"] = strconv.Itoa(originalHeight)
		}

		_, err = s.storage.Upload(bytes.NewReader(fileData), fileKey, uploadOpts)
		if err != nil {
			return nil, fmt.Errorf("erro ao salvar arquivo: %w", err)
		}

		// Criar ProcessedImageResult com dimensões para incluir no metadata
		processedResult = &ProcessedImageResult{
			OriginalKey:    fileKey,
			OriginalWidth:  originalWidth,
			OriginalHeight: originalHeight,
			OriginalSize:   int64(len(fileData)),
			Variants:       []ImageVariant{},
		}
	}

	// Criar e salvar metadata.json
	metadata, err := s.createAndSaveMetadata(
		tenantID,
		entity,
		entityID,
		item,
		fileKey,
		processedResult,
		uploadOpts,
		int64(len(fileData)),
	)
	if err != nil {
		return nil, fmt.Errorf("erro ao criar metadata: %w", err)
	}

	return metadata, nil
}

// UploadMedia handles validation and delegates persistence.
// POST: substitui todas as imagens (deleta todas e cria novas)
func (s *MediaService) UploadMedia(ctx context.Context, input UploadMediaInput) ([]domain.MediaUploadResult, error) {
	if len(input.Items) == 0 {
		return nil, fmt.Errorf("nenhuma mídia enviada")
	}
	if len(input.Items) > maxUploadItems {
		return nil, ErrTooManyUploadItems
	}

	// POST substitui tudo: deletar todos os arquivos e metadados existentes
	prefix := filepath.Join(input.TenantID, input.Entity, input.EntityID) + "/"
	// Tentar deletar, mas não falhar se não existir (primeira vez)
	_ = s.storage.DeletePrefix(prefix)

	var results []domain.MediaUploadResult
	for idx, item := range input.Items {
		order := idx + 1
		if item.Order != nil {
			order = *item.Order
		}

		metadata, err := s.processUploadItem(input.TenantID, input.Entity, input.EntityID, item, order)
		if err != nil {
			return nil, err
		}

		results = append(results, domain.MediaUploadResult{
			Metadata: metadata,
		})
	}

	return results, nil
}

// UpsertMedia adiciona ou substitui arquivos específicos (PUT/PATCH)
// Se o arquivo já existe (mesmo nome), substitui; caso contrário, adiciona
func (s *MediaService) UpsertMedia(ctx context.Context, input UploadMediaInput) ([]domain.MediaUploadResult, error) {
	if len(input.Items) == 0 {
		return nil, fmt.Errorf("nenhuma mídia enviada")
	}
	if len(input.Items) > maxUploadItems {
		return nil, ErrTooManyUploadItems
	}

	var results []domain.MediaUploadResult
	for idx, item := range input.Items {
		order := idx + 1
		if item.Order != nil {
			order = *item.Order
		}

		// Verificar se já existe metadata para este arquivo
		originalFilename := item.FileHeader.Filename
		existingMetadataKey := s.buildMetadataKey(input.TenantID, input.Entity, input.EntityID, originalFilename)

		// Se existir, deletar o arquivo original e suas variantes antes de substituir
		existingMetadata, err := s.storage.Download(existingMetadataKey)
		if err == nil {
			// Metadata existe, vamos deletar os arquivos associados
			var metadata domain.MediaMetadata
			if err := json.Unmarshal(existingMetadata, &metadata); err == nil {
				// Deletar todos os arquivos do metadata existente (original + variantes)
				for _, file := range metadata.Files {
					// file.URL já está no formato correto (tenant/entity/id/...)
					// Ignorar erros (arquivo pode não existir mais)
					_ = s.storage.Delete(file.URL)
				}
			}
			// Deletar o metadata antigo
			_ = s.storage.Delete(existingMetadataKey)
		}

		// Processar e salvar o novo arquivo (reutiliza processUploadItem)
		metadata, err := s.processUploadItem(input.TenantID, input.Entity, input.EntityID, item, order)
		if err != nil {
			return nil, err
		}

		results = append(results, domain.MediaUploadResult{
			Metadata: metadata,
		})
	}

	return results, nil
}

// UpdateMedia updates metadata only (no file replacement).
func (s *MediaService) UpdateMedia(ctx context.Context, input UpdateMediaInput) ([]domain.MediaUploadResult, error) {
	if len(input.Items) == 0 {
		return nil, fmt.Errorf("nenhuma mídia enviada")
	}
	if len(input.Items) > maxUpdateItems {
		return nil, ErrTooManyUpdateItems
	}

	// TODO: integrate with repository/database to persist metadata.
	var results []domain.MediaUploadResult
	for range input.Items {
		// TODO: implementar atualização de metadata
		// Por enquanto, retornar resultado vazio
		results = append(results, domain.MediaUploadResult{})
	}

	return results, nil
}

var (
	ErrMediaNotFound = errors.New("mídia não encontrada")
)

func (s *MediaService) DeleteMedia(ctx context.Context, tenantID string, entity string, entityID string) error {
	// Construir o prefixo do diretório: {tenantId}/{entity}/{entityId}/
	prefix := filepath.Join(tenantID, entity, entityID) + "/"

	// Verificar se existem objetos com esse prefixo
	keys, err := s.storage.ListObjects(prefix)
	if err != nil {
		return fmt.Errorf("erro ao verificar existência de mídia: %w", err)
	}

	if len(keys) == 0 {
		return ErrMediaNotFound
	}

	// Deletar todos os objetos com esse prefixo
	if err := s.storage.DeletePrefix(prefix); err != nil {
		return fmt.Errorf("erro ao deletar mídia: %w", err)
	}

	return nil
}

// GetMediaMetadata retorna todos os metadados de uma entidade (todos os metadata.json do diretório)
func (s *MediaService) GetMediaMetadata(ctx context.Context, tenantID string, entity string, entityID string) ([]*domain.MediaMetadata, error) {
	// Construir o prefixo do diretório
	prefix := filepath.Join(tenantID, entity, entityID) + "/"

	// Listar todos os objetos com o prefixo
	keys, err := s.storage.ListObjects(prefix)
	if err != nil {
		return nil, fmt.Errorf("erro ao listar objetos: %w", err)
	}

	// Filtrar apenas arquivos metadata-*.json
	var metadataKeys []string
	for _, key := range keys {
		if strings.HasPrefix(filepath.Base(key), "metadata-") && strings.HasSuffix(key, ".json") {
			metadataKeys = append(metadataKeys, key)
		}
	}

	if len(metadataKeys) == 0 {
		return nil, ErrMetadataNotFound
	}

	// Baixar e parsear cada metadata.json
	var metadatas []*domain.MediaMetadata
	for _, metadataKey := range metadataKeys {
		metadataData, err := s.storage.Download(metadataKey)
		if err != nil {
			// Logar erro mas continuar com outros metadados
			fmt.Printf("Erro ao baixar metadata %s: %v\n", metadataKey, err)
			continue
		}

		var metadata domain.MediaMetadata
		if err := json.Unmarshal(metadataData, &metadata); err != nil {
			// Logar erro mas continuar com outros metadados
			fmt.Printf("Erro ao parsear metadata %s: %v\n", metadataKey, err)
			continue
		}

		metadatas = append(metadatas, &metadata)
	}

	if len(metadatas) == 0 {
		return nil, ErrMetadataNotFound
	}

	return metadatas, nil
}

// buildStorageKey constrói a chave de armazenamento no S3
// Se processed = false: {tenantId}/{entidade}/{id}/arquivo.jpg
// Se processed = true: {tenantId}/{entidade}/{id}/original/arquivo.jpg (para processamento futuro)
func (s *MediaService) buildStorageKey(tenantID string, entity string, entityID string, filename string, processed bool) string {
	safeName := utils.SanitizeFilename(filename)

	if processed {
		// Quando houver processamento: {tenantId}/{entidade}/{id}/original/arquivo.jpg
		return filepath.Join(tenantID, entity, entityID, "original", safeName)
	}

	// Sem processamento: {tenantId}/{entidade}/{id}/arquivo.jpg
	return filepath.Join(tenantID, entity, entityID, safeName)
}

func (s *MediaService) publicURL(key string) string {
	// TODO: derive from CDN/base URL config.
	return key
}

// buildUploadOptions cria tags e metadados para o upload do S3
func (s *MediaService) buildUploadOptions(tenantID string, entity string, entityID string, item domain.MediaUploadItem, order int) *storage.UploadOptions {
	opts := &storage.UploadOptions{
		Metadata: make(map[string]string),
		Tags:     make(map[string]string),
	}

	// Metadados (custom headers, acessíveis via GetObject)
	opts.Metadata["tenant-id"] = tenantID
	opts.Metadata["entity"] = entity
	opts.Metadata["entity-id"] = entityID
	opts.Metadata["media-type"] = item.Type
	if item.Label != "" {
		opts.Metadata["label"] = item.Label
	}
	opts.Metadata["order"] = strconv.Itoa(order)
	if item.SimpleAttributeID != nil {
		opts.Metadata["simple-attribute-id"] = strconv.FormatInt(*item.SimpleAttributeID, 10)
	}

	// Tags (para filtragem e organização no S3) - apenas para S3, não para metadata
	// As tags do metadata serão criadas separadamente sem incluir TenantID, Entity, EntityID
	opts.Tags["TenantID"] = tenantID
	opts.Tags["Entity"] = entity
	opts.Tags["EntityID"] = entityID
	opts.Tags["Type"] = item.Type
	if item.Label != "" {
		opts.Tags["Label"] = item.Label
	}
	opts.Tags["Order"] = strconv.Itoa(order)
	if item.SimpleAttributeID != nil {
		opts.Tags["SimpleAttributeID"] = strconv.FormatInt(*item.SimpleAttributeID, 10)
	}

	// Adicionar tags extras (campos adicionais enviados no form)
	if item.ExtraTags != nil {
		for key, value := range item.ExtraTags {
			// Capitalizar a primeira letra para manter consistência
			tagKey := strings.ToUpper(string(key[0])) + key[1:]
			opts.Tags[tagKey] = value
		}
	}

	return opts
}

// createAndSaveMetadata cria e salva o arquivo metadata.json
func (s *MediaService) createAndSaveMetadata(
	tenantID string,
	entity string,
	entityID string,
	item domain.MediaUploadItem,
	fileKey string,
	processedResult *ProcessedImageResult,
	uploadOpts *storage.UploadOptions,
	fileSize int64,
) (*domain.MediaMetadata, error) {
	// Coletar tags (excluindo TenantID, Entity, EntityID que estão na raiz)
	tags := make(map[string]string)

	if uploadOpts != nil && uploadOpts.Tags != nil {
		for k, v := range uploadOpts.Tags {
			// Excluir tags que estão na raiz do metadata
			if k == "TenantID" || k == "Entity" || k == "EntityID" {
				continue
			}
			// Converter para camelCase
			tags[utils.ToCamelCase(k)] = v
		}
	} else {
		// Se não houver uploadOpts, criar tags básicas
		tags["type"] = item.Type
		if item.Label != "" {
			tags["label"] = item.Label
		}
		// Incluir tags extras diretamente do item
		if item.ExtraTags != nil {
			for key, value := range item.ExtraTags {
				tags[utils.ToCamelCase(key)] = value
			}
		}
	}

	// Coletar informações dos arquivos
	var files []domain.FileMetadata

	if processedResult != nil && processedResult.OriginalKey != "" {
		// Adicionar original (com ou sem transformações)
		originalExt := filepath.Ext(processedResult.OriginalKey)
		originalFormat := strings.TrimPrefix(originalExt, ".")
		if originalFormat == "" {
			originalFormat = "unknown"
		}

		now := time.Now().Format(time.RFC3339)
		files = append(files, domain.FileMetadata{
			URL:            s.publicURL(processedResult.OriginalKey),
			Width:          processedResult.OriginalWidth,
			Height:         processedResult.OriginalHeight,
			Format:         originalFormat,
			Size:           processedResult.OriginalSize,
			Transformation: false,
			Filename:       filepath.Base(processedResult.OriginalKey),
			CreatedAt:      now,
		})

		// Adicionar variações (se houver)
		for _, variant := range processedResult.Variants {
			files = append(files, domain.FileMetadata{
				URL:                s.publicURL(variant.Key),
				Width:              variant.Width,
				Height:             variant.Height,
				Format:             variant.Format,
				Size:               variant.Size,
				Transformation:     true,
				TransformationName: variant.ResolutionName,
				Filename:           variant.Filename,
				CreatedAt:          now,
			})
		}
	} else {
		// Fallback: sem processamento e sem processedResult (caso raro)
		ext := filepath.Ext(fileKey)
		format := strings.TrimPrefix(ext, ".")
		if format == "" {
			format = "unknown"
		}

		now := time.Now().Format(time.RFC3339)
		files = append(files, domain.FileMetadata{
			URL:            s.publicURL(fileKey),
			Width:          0,
			Height:         0,
			Format:         format,
			Size:           fileSize,
			Transformation: false,
			Filename:       filepath.Base(fileKey),
			CreatedAt:      now,
		})
	}

	// Criar metadata
	metadata := &domain.MediaMetadata{
		TenantID: tenantID,
		Entity:   entity,
		EntityID: entityID,
		Tags:     tags,
		Files:    files,
	}

	// Salvar metadata.json no S3 (usando o nome do arquivo original como identificador)
	// Extrair o nome do arquivo original do item
	originalFilename := item.FileHeader.Filename
	metadataKey := s.buildMetadataKey(tenantID, entity, entityID, originalFilename)
	metadataJSON, err := json.MarshalIndent(metadata, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("erro ao serializar metadata: %w", err)
	}

	metadataOpts := &storage.UploadOptions{
		Metadata: map[string]string{
			"type": "metadata",
		},
		Tags: map[string]string{
			"Type": "metadata",
		},
	}

	_, err = s.storage.Upload(bytes.NewReader(metadataJSON), metadataKey, metadataOpts)
	if err != nil {
		return nil, fmt.Errorf("erro ao salvar metadata.json: %w", err)
	}

	return metadata, nil
}

// buildMetadataKey constrói a chave para o arquivo metadata.json de uma imagem específica
func (s *MediaService) buildMetadataKey(tenantID string, entity string, entityID string, originalFilename string) string {
	// Usar o nome do arquivo original (sem extensão) como parte do nome do metadata
	baseName := strings.TrimSuffix(originalFilename, filepath.Ext(originalFilename))
	// Sanitizar o nome para evitar caracteres problemáticos
	baseName = strings.ReplaceAll(baseName, " ", "_")
	baseName = strings.ReplaceAll(baseName, "/", "_")
	baseName = strings.ReplaceAll(baseName, "\\", "_")
	return filepath.Join(tenantID, entity, entityID, fmt.Sprintf("metadata-%s.json", baseName))
}
