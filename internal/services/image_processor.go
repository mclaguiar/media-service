package services

import (
	"bytes"
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"image"
	"io"
	"path/filepath"
	"strings"

	"github.com/chai2010/webp"
	"github.com/disintegration/imaging"

	"media-service/internal/config"
	"media-service/internal/storage"
	"media-service/internal/utils"
)

// ImageProcessor processa imagens e gera transformações
type ImageProcessor struct {
	storage storage.Storage
	config  *config.Config
}

func NewImageProcessor(storage storage.Storage, cfg *config.Config) *ImageProcessor {
	return &ImageProcessor{
		storage: storage,
		config:  cfg,
	}
}

// ProcessedImageResult contém informações sobre uma imagem processada
type ProcessedImageResult struct {
	OriginalKey    string         // Chave do arquivo original
	OriginalWidth  int            // Largura da imagem original
	OriginalHeight int            // Altura da imagem original
	OriginalSize   int64          // Tamanho do arquivo original em bytes
	Variants       []ImageVariant // Variações geradas
	ContentHash    string         // Hash do conteúdo original para cache busting
}

// ImageVariant representa uma variação de imagem gerada
type ImageVariant struct {
	Key            string // Chave no S3
	Width          int
	Height         int
	Format         string
	Quality        int
	Filename       string
	Size           int64  // Tamanho do arquivo em bytes
	ResolutionName string // Nome da resolução (ex: "large", "medium", "small")
}

// ProcessImage processa uma imagem e gera as transformações configuradas
func (p *ImageProcessor) ProcessImage(
	tenantID string,
	entity string,
	entityID string,
	originalFilename string,
	imageData io.Reader,
) (*ProcessedImageResult, error) {
	// Ler a imagem original
	imgData, err := io.ReadAll(imageData)
	if err != nil {
		return nil, fmt.Errorf("erro ao ler imagem: %w", err)
	}

	// Decodificar a imagem
	img, _, err := image.Decode(bytes.NewReader(imgData))
	if err != nil {
		return nil, fmt.Errorf("erro ao decodificar imagem: %w", err)
	}

	// Obter dimensões da imagem original
	bounds := img.Bounds()
	originalWidth := bounds.Dx()
	originalHeight := bounds.Dy()
	originalSize := int64(len(imgData))

	// Calcular hash do conteúdo para cache busting
	contentHash := p.calculateContentHash(imgData)

	// Verificar se há transformações configuradas para esta entidade (thread-safe)
	transformations := p.config.GetTransformations(entity)
	if len(transformations) == 0 {
		// Sem transformações, retornar apenas o original
		return &ProcessedImageResult{
			OriginalKey:    "",
			OriginalWidth:  originalWidth,
			OriginalHeight: originalHeight,
			OriginalSize:   originalSize,
			Variants:       []ImageVariant{},
			ContentHash:    contentHash,
		}, nil
	}

	// Salvar o original primeiro
	originalKey := p.buildOriginalKey(tenantID, entity, entityID, originalFilename)
	originalOpts := &storage.UploadOptions{
		Metadata: map[string]string{
			"type":   "original",
			"width":  fmt.Sprintf("%d", originalWidth),
			"height": fmt.Sprintf("%d", originalHeight),
			"hash":   contentHash, // Adicionar hash aos metadados
		},
		Tags: map[string]string{
			"Type":   "original",
			"Width":  fmt.Sprintf("%d", originalWidth),
			"Height": fmt.Sprintf("%d", originalHeight),
			"Hash":   contentHash, // Adicionar hash às tags
		},
	}

	_, err = p.storage.Upload(bytes.NewReader(imgData), originalKey, originalOpts)
	if err != nil {
		return nil, fmt.Errorf("erro ao salvar original: %w", err)
	}

	var variants []ImageVariant

	// Processar cada transformação configurada
	for _, transformation := range transformations {
		for _, resolution := range transformation.Resolutions {
			// Gerar a imagem transformada
			variant, err := p.generateVariant(
				img,
				transformation,
				resolution,
				tenantID,
				entity,
				entityID,
				originalFilename,
				contentHash, // Passar hash para generateVariant
			)
			if err != nil {
				return nil, fmt.Errorf("erro ao gerar variação: %w", err)
			}

			variants = append(variants, *variant)
		}
	}

	return &ProcessedImageResult{
		OriginalKey:    originalKey,
		OriginalWidth:  originalWidth,
		OriginalHeight: originalHeight,
		OriginalSize:   originalSize,
		Variants:       variants,
		ContentHash:    contentHash, // Incluir hash no resultado
	}, nil
}

// generateVariant gera uma variação de imagem
func (p *ImageProcessor) generateVariant(
	img image.Image,
	transformation config.Transformation,
	resolution config.Resolution,
	tenantID string,
	entity string,
	entityID string,
	originalFilename string,
	contentHash string, // Hash do conteúdo original para cache busting
) (*ImageVariant, error) {
	// Redimensionar a imagem
	resized := imaging.Resize(img, resolution.Width, resolution.Height, imaging.Lanczos)

	// Gerar o nome do arquivo transformado (com hash para cache busting)
	transformedFilename := transformation.BuildTransformedFilename(originalFilename, resolution, contentHash)

	// Construir a chave de armazenamento
	variantKey := p.buildVariantKey(tenantID, entity, entityID, transformedFilename)

	// Codificar a imagem no formato especificado
	var encodedData []byte
	var err error

	switch strings.ToLower(transformation.Format) {
	case "webp":
		encodedData, err = p.encodeWebP(resized, resolution.Quality)
	case "jpg", "jpeg":
		encodedData, err = p.encodeJPEG(resized, resolution.Quality)
	case "png":
		encodedData, err = p.encodePNG(resized)
	default:
		// Se o formato não for suportado, usar JPEG como fallback
		encodedData, err = p.encodeJPEG(resized, resolution.Quality)
	}

	if err != nil {
		return nil, fmt.Errorf("erro ao codificar imagem: %w", err)
	}

	// Upload da variação
	uploadOpts := &storage.UploadOptions{
		Metadata: map[string]string{
			"type":       "variant",
			"format":     transformation.Format,
			"width":      fmt.Sprintf("%d", resolution.Width),
			"height":     fmt.Sprintf("%d", resolution.Height),
			"quality":    fmt.Sprintf("%d", resolution.Quality),
			"resolution": resolution.Name,
		},
		Tags: map[string]string{
			"Type":       "variant",
			"Format":     transformation.Format,
			"Width":      fmt.Sprintf("%d", resolution.Width),
			"Height":     fmt.Sprintf("%d", resolution.Height),
			"Resolution": resolution.Name,
		},
	}

	_, err = p.storage.Upload(bytes.NewReader(encodedData), variantKey, uploadOpts)
	if err != nil {
		return nil, fmt.Errorf("erro ao fazer upload da variação: %w", err)
	}

	return &ImageVariant{
		Key:            variantKey,
		Width:          resolution.Width,
		Height:         resolution.Height,
		Format:         transformation.Format,
		Quality:        resolution.Quality,
		Filename:       transformedFilename,
		Size:           int64(len(encodedData)),
		ResolutionName: resolution.Name,
	}, nil
}

// encodeWebP codifica uma imagem em formato WebP
func (p *ImageProcessor) encodeWebP(img image.Image, quality int) ([]byte, error) {
	var buf bytes.Buffer
	options := &webp.Options{
		Lossless: false,
		Quality:  float32(quality),
	}
	err := webp.Encode(&buf, img, options)
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// encodeJPEG codifica uma imagem em formato JPEG
func (p *ImageProcessor) encodeJPEG(img image.Image, quality int) ([]byte, error) {
	var buf bytes.Buffer
	err := imaging.Encode(&buf, img, imaging.JPEG, imaging.JPEGQuality(quality))
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// encodePNG codifica uma imagem em formato PNG
func (p *ImageProcessor) encodePNG(img image.Image) ([]byte, error) {
	var buf bytes.Buffer
	err := imaging.Encode(&buf, img, imaging.PNG)
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// buildOriginalKey constrói a chave para o arquivo original
func (p *ImageProcessor) buildOriginalKey(tenantID string, entity string, entityID string, filename string) string {
	safeName := utils.SanitizeFilename(filename)
	return filepath.Join(tenantID, entity, entityID, "original", safeName)
}

// buildVariantKey constrói a chave para uma variação
func (p *ImageProcessor) buildVariantKey(tenantID string, entity string, entityID string, filename string) string {
	return filepath.Join(tenantID, entity, entityID, filename)
}

// calculateContentHash calcula o hash MD5 do conteúdo do arquivo para cache busting
// Retorna os primeiros 12 caracteres do hash (balance entre tamanho e unicidade)
func (p *ImageProcessor) calculateContentHash(data []byte) string {
	hash := md5.Sum(data)
	hashStr := hex.EncodeToString(hash[:])
	// Retornar apenas primeiros 12 caracteres (suficiente para evitar colisões práticas)
	// Pode ser configurado no futuro se necessário
	if len(hashStr) > 12 {
		return hashStr[:12]
	}
	return hashStr
}
