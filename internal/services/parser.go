package services

import (
	"errors"
	"fmt"
	"mime/multipart"
	"net/http"
	"strconv"
	"strings"

	"media-service/internal/config"
	"media-service/internal/domain"
	"media-service/internal/utils"
)

// ParseUploadRequest parseia a requisição multipart e retorna os itens de upload
// Valida atributos baseado na configuração dinâmica da entidade
func (s *MediaService) ParseUploadRequest(r *http.Request, entity string) ([]domain.MediaUploadItem, error) {
	// Obter configuração da entidade para validação
	var entityConfig *config.EntityConfig
	var maxItems int = 10 // default

	// Obter configuração de entidades de forma thread-safe
	entitiesConfig := s.config.GetEntitiesConfig()
	if entitiesConfig != nil {
		cfg, err := entitiesConfig.GetEntityConfig(entity)
		if err == nil {
			entityConfig = cfg
			maxItems = cfg.MaxImages
			if maxItems <= 0 {
				maxItems = 10 // fallback
			}
		}
	}

	var items []domain.MediaUploadItem

	// Verificar se há campos no formato direto (sem array) - apenas para o primeiro item
	hasDirectFormat := false
	if r.MultipartForm != nil {
		// Verificar se existe "file" diretamente (sem prefixo de array)
		if files := r.MultipartForm.File["file"]; len(files) > 0 {
			hasDirectFormat = true
		}
		// Também verificar se existe "type" diretamente (sem prefixo de array)
		// e não existe nenhum campo no formato [0][type]
		if !hasDirectFormat {
			typeVal := utils.TrimQuotes(r.FormValue("type"))
			if typeVal != "" {
				// Verificar se não existe formato array para garantir que é formato direto
				if r.FormValue("[0][type]") == "" && r.FormValue("midias[0][type]") == "" {
					hasDirectFormat = true
				}
			}
		}
	}

	for i := 0; i < maxItems; i++ {
		var prefixes []string

		// Se for o primeiro item e houver formato direto, usar campos diretos
		if i == 0 && hasDirectFormat {
			prefixes = []string{""} // Prefixo vazio para campos diretos
		} else {
			prefixes = []string{
				fmt.Sprintf("midias[%d]", i), // legacy
				fmt.Sprintf("[%d]", i),       // simplified
			}
		}

		getVal := func(key string) string {
			// Primeiro tentar formato direto (sem prefixo) - sempre para o primeiro item
			if i == 0 {
				if v := r.FormValue(key); v != "" {
					// Remover aspas se houver
					return utils.TrimQuotes(v)
				}
			}
			// Depois tentar formato array
			for _, p := range prefixes {
				if p == "" {
					continue // Já tentamos formato direto acima
				}
				if v := r.FormValue(p + "[" + key + "]"); v != "" {
					// Remover aspas se houver
					return utils.TrimQuotes(v)
				}
			}
			return ""
		}

		getFiles := func(key string) []*multipart.FileHeader {
			// Primeiro tentar formato direto (sem prefixo) - sempre para o primeiro item
			if i == 0 {
				// Tentar buscar diretamente pelo nome da chave
				if files, exists := r.MultipartForm.File[key]; exists {
					if len(files) > 0 {
						return files
					}
				}
			}
			// Depois tentar formato array
			for _, p := range prefixes {
				if p == "" {
					continue // Já tentamos formato direto acima
				}
				fileKey := p + "[" + key + "]"
				if files, exists := r.MultipartForm.File[fileKey]; exists {
					if len(files) > 0 {
						return files
					}
				}
			}
			return nil
		}

		// Buscar arquivo primeiro (pode existir sem tipo)
		fileHeaders := getFiles("file")
		tipo := getVal("type")

		// Se não encontrou nem tipo nem arquivo, parar a iteração
		if tipo == "" && len(fileHeaders) == 0 {
			if i == 0 {
				continue
			}
			break
		}

		// Se encontrou arquivo mas não tipo, usar "image" como padrão
		if tipo == "" && len(fileHeaders) > 0 {
			tipo = domain.MediaTypeImage
		}

		// Se encontrou tipo mas não arquivo, erro
		if tipo != "" && len(fileHeaders) == 0 {
			if i == 0 {
				return nil, fmt.Errorf("file obrigatório")
			}
			return nil, fmt.Errorf("[%d].file obrigatório", i)
		}

		// Se não encontrou arquivo após todas as tentativas, erro
		if len(fileHeaders) == 0 {
			if i == 0 {
				return nil, fmt.Errorf("file obrigatório")
			}
			return nil, fmt.Errorf("[%d].file obrigatório", i)
		}

		// Normalizar tipo (aceitar "imagem" como sinônimo de "image")
		if tipo != domain.MediaTypeImage && strings.ToLower(tipo) != "imagem" {
			if i == 0 {
				return nil, fmt.Errorf("type inválido: apenas 'image' ou 'imagem'")
			}
			return nil, fmt.Errorf("[%d].type inválido: apenas 'image' ou 'imagem'", i)
		}
		// Normalizar para "image"
		if strings.ToLower(tipo) == "imagem" {
			tipo = domain.MediaTypeImage
		}

		var orderPtr *int
		if v := getVal("order"); v != "" {
			if n, err := strconv.Atoi(v); err == nil {
				orderPtr = &n
			} else {
				return nil, fmt.Errorf("[%d].order inválido", i)
			}
		}

		var attrPtr *int64
		if v := getVal("idAtributoSimples"); v != "" {
			if n, err := strconv.ParseInt(v, 10, 64); err == nil {
				attrPtr = &n
			} else {
				return nil, fmt.Errorf("[%d].idAtributoSimples inválido", i)
			}
		}

		// Validar atributos obrigatórios se houver configuração
		if entityConfig != nil {
			for _, requiredAttr := range entityConfig.RequiredAttributes {
				value := getVal(requiredAttr)
				// "file" é tratado separadamente, verificar apenas outros atributos
				if requiredAttr != "file" && value == "" {
					if i == 0 {
						return nil, fmt.Errorf("atributo obrigatório '%s' não fornecido", requiredAttr)
					}
					return nil, fmt.Errorf("[%d].%s obrigatório", i, requiredAttr)
				}
			}
		}

		// Coletar todos os campos adicionais (exceto os conhecidos e file) como tags
		extraTags := make(map[string]string)
		knownFields := map[string]bool{
			"type":              true,
			"file":              true,
			"label":             true,
			"order":             true,
			"idAtributoSimples": true,
		}

		// Iterar sobre todos os campos do form para encontrar campos extras
		for _, prefix := range prefixes {
			for key := range r.MultipartForm.Value {
				var fieldName string
				var isItemField bool

				// Se for formato direto (i == 0 e prefix vazio)
				if i == 0 && prefix == "" {
					// Campos diretos: key é o próprio fieldName
					fieldName = key
					// Verificar se não é um campo de arquivo
					if _, exists := r.MultipartForm.File[key]; !exists {
						isItemField = true
					}
				} else if prefix != "" {
					// Formato 1: [0][fieldName] ou midias[0][fieldName]
					fieldPrefix := prefix + "["
					if strings.HasPrefix(key, fieldPrefix) && strings.HasSuffix(key, "]") {
						fieldName = strings.TrimPrefix(key, fieldPrefix)
						fieldName = strings.TrimSuffix(fieldName, "]")
						isItemField = true
					} else if strings.HasPrefix(key, prefix) {
						// Formato 2: [0]fieldName ou midias[0]fieldName (sem colchetes aninhados)
						fieldName = strings.TrimPrefix(key, prefix)
						// Verificar se não é um campo de arquivo
						if _, exists := r.MultipartForm.File[key]; !exists {
							isItemField = true
						}
					}
				}

				// Se for um campo deste item e não for conhecido, validar e adicionar como tag
				if isItemField && !knownFields[fieldName] && fieldName != "file" && fieldName != "" {
					value := ""
					if values := r.MultipartForm.Value[key]; len(values) > 0 && values[0] != "" {
						value = utils.TrimQuotes(values[0])
					}

					// Validar atributo se houver configuração
					if entityConfig != nil {
						if err := entityConfig.ValidateAttribute(fieldName, value, false); err != nil {
							if i == 0 {
								return nil, fmt.Errorf("atributo '%s': %w", fieldName, err)
							}
							return nil, fmt.Errorf("[%d].%s: %w", i, fieldName, err)
						}
					}

					if value != "" {
						extraTags[fieldName] = value
					}
				}
			}
		}

		item := domain.MediaUploadItem{
			Type:              tipo,
			Label:             getVal("label"),
			Order:             orderPtr,
			SimpleAttributeID: attrPtr,
			FileHeader:        fileHeaders[0],
			ExtraTags:         extraTags,
		}
		items = append(items, item)
	}

	if len(items) == 0 {
		return nil, errors.New("nenhuma mídia encontrada")
	}

	return items, nil
}

// ValidateEntity valida e parseia entity e entityID usando configuração dinâmica
func (s *MediaService) ValidateEntity(entity string, entityIDStr string) (string, string, error) {
	entity = utils.NormalizeString(entity)

	if entity == "" {
		return "", "", errors.New("entity obrigatória")
	}

	// Validar se a entidade é permitida
	if !s.config.IsEntityAllowed(entity) {
		return "", "", fmt.Errorf("entidade '%s' não permitida", entity)
	}

	if entityIDStr == "" {
		return "", "", errors.New("entityId obrigatório")
	}

	// Se temos configuração dinâmica, usar ela (thread-safe)
	entitiesConfig := s.config.GetEntitiesConfig()
	if entitiesConfig != nil {
		entityConfig, err := entitiesConfig.GetEntityConfig(entity)
		if err == nil {
			// Validar usando o padrão regex configurado
			if err := entityConfig.ValidateEntityID(entityIDStr); err != nil {
				return "", "", err
			}
			return entity, entityIDStr, nil
		}
	}

	// Fallback: se não há configuração, aceitar qualquer string não vazia
	return entity, entityIDStr, nil
}
