package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"media-service/internal/config"
)

type StatusHandler struct {
	config *config.Config
}

func NewStatusHandler(cfg *config.Config) *StatusHandler {
	return &StatusHandler{
		config: cfg,
	}
}

// Status retorna o status da aplicação com todas as configurações carregadas
func (h *StatusHandler) Status(w http.ResponseWriter, r *http.Request) {
	status := h.buildStatus()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(status); err != nil {
		http.Error(w, "Failed to encode status", http.StatusInternalServerError)
		return
	}
}

// PrintStatus imprime o status formatado no console (usado no startup)
func PrintStatus(cfg *config.Config) {
	fmt.Println("\n" + strings.Repeat("=", 80))
	fmt.Println("MEDIA SERVICE - CONFIGURAÇÕES CARREGADAS")
	fmt.Println(strings.Repeat("=", 80))

	// Configurações do servidor
	fmt.Println("\nSERVIDOR:")
	fmt.Printf("  • Endereço: %s\n", cfg.ServerAddress)
	fmt.Printf("  • Log Level: %s\n", cfg.LogLevel)

	// Configurações de autenticação
	fmt.Println("\nAUTENTICAÇÃO:")
	if cfg.AuthConfig != nil && cfg.AuthConfig.Enabled {
		fmt.Println("  • Status: HABILITADA")
		fmt.Printf("  • Métodos configurados: %d\n", len(cfg.AuthConfig.Methods))
		for i, method := range cfg.AuthConfig.Methods {
			fmt.Printf("    [%d] Tipo: %s\n", i+1, method.Type)
			if method.JWT != nil {
				fmt.Printf("         Validation: %s\n", method.JWT.ValidationType)
				if method.JWT.ClaimsExtraction.TenantID != "" {
					fmt.Printf("         Tenant Claim: %s\n", method.JWT.ClaimsExtraction.TenantID)
				}
				if method.JWT.ClaimsExtraction.UserID != "" {
					fmt.Printf("         User Claim: %s\n", method.JWT.ClaimsExtraction.UserID)
				}
			}
			if method.APIKey != nil {
				fmt.Printf("         Header: %s\n", method.APIKey.HeaderName)
			}
		}
	} else {
		fmt.Println("  • Status: DESABILITADA")
	}

	// Configurações de multitenancy
	fmt.Println("\nMULTITENANCY:")
	if cfg.TenantConfig != nil && cfg.TenantConfig.Enabled {
		fmt.Println("  • Status: HABILITADO")
		fmt.Printf("  • Método de identificação: %s\n", cfg.TenantConfig.Identification.Method)
		switch cfg.TenantConfig.Identification.Method {
		case "header":
			fmt.Printf("  • Header: %s\n", cfg.TenantConfig.Identification.HeaderName)
		case "jwt":
			fmt.Printf("  • JWT Attribute: %s\n", cfg.TenantConfig.Identification.JWTAttribute)
		case "subdomain":
			fmt.Printf("  • Pattern: %s\n", cfg.TenantConfig.Identification.SubdomainPattern)
		case "path":
			fmt.Printf("  • Prefix: %s\n", cfg.TenantConfig.Identification.PathPrefix)
		}
		fmt.Println("  • AVISO: Tenant é OBRIGATÓRIO quando multitenancy está habilitado")
	} else {
		fmt.Println("  • Status: DESABILITADO")
	}

	// Configurações de entidades
	fmt.Println("\nENTIDADES:")
	if cfg.EntitiesConfig != nil && len(cfg.EntitiesConfig.Entities) > 0 {
		fmt.Printf("  • Total de entidades configuradas: %d\n", len(cfg.EntitiesConfig.Entities))
		for entityName, entityConfig := range cfg.EntitiesConfig.Entities {
			fmt.Printf("  • %s:\n", strings.ToUpper(entityName))
			fmt.Printf("      - Max Images: %d\n", entityConfig.MaxImages)
			if len(entityConfig.RequiredAttributes) > 0 {
				fmt.Printf("      - Atributos obrigatórios: %s\n", strings.Join(entityConfig.RequiredAttributes, ", "))
			}
			if len(entityConfig.AllowedAttributes) > 0 {
				fmt.Printf("      - Atributos permitidos: %s\n", strings.Join(entityConfig.AllowedAttributes, ", "))
			}
			fmt.Printf("      - Permite atributos extras: %v\n", entityConfig.AllowExtraAttributes)
			if entityConfig.EntityIDPattern != "" {
				fmt.Printf("      - Pattern ID: %s\n", entityConfig.EntityIDPattern)
			}
		}
	} else if len(cfg.AllowedEntities) > 0 {
		fmt.Printf("  • Entidades permitidas (legado): %s\n", strings.Join(cfg.AllowedEntities, ", "))
	} else {
		fmt.Println("  • AVISO: Nenhuma entidade configurada")
	}

	// Configurações de transformações
	fmt.Println("\nTRANSFORMAÇÕES DE IMAGEM:")
	if cfg.Transformations != nil && len(cfg.Transformations.Entities) > 0 {
		fmt.Printf("  • Entidades com transformações: %d\n", len(cfg.Transformations.Entities))
		for entityName, entityTransforms := range cfg.Transformations.Entities {
			fmt.Printf("  • %s:\n", strings.ToUpper(entityName))
			for i, transform := range entityTransforms.Transformations {
				fmt.Printf("      [%d] Formato: %s\n", i+1, transform.Format)
				fmt.Printf("          Resoluções: %d\n", len(transform.Resolutions))
				for _, res := range transform.Resolutions {
					fmt.Printf("            - %s: %dx%d (prefix: %s, suffix: %s, quality: %d)\n",
						res.Name, res.Width, res.Height, res.Prefix, res.Suffix, res.Quality)
				}
				if transform.Naming != "" {
					fmt.Printf("          Naming: %s\n", transform.Naming)
				}
			}
		}
	} else {
		fmt.Println("  • AVISO: Nenhuma transformação configurada")
	}

	// Configurações de storage
	fmt.Println("\nSTORAGE:")
	fmt.Printf("  • Região: %s\n", cfg.AWSRegion)
	fmt.Printf("  • Bucket: %s\n", cfg.AWSBucket)
	if cfg.AWSEndpoint != "" {
		fmt.Printf("  • Endpoint: %s\n", cfg.AWSEndpoint)
	}
	fmt.Printf("  • TLS Insecure: %v\n", cfg.AWSTLSInsecure)

	fmt.Println("\n" + strings.Repeat("=", 80))
	fmt.Println()
}

// buildStatus constrói o objeto de status para resposta JSON
func (h *StatusHandler) buildStatus() map[string]interface{} {
	status := map[string]interface{}{
		"status": "ok",
		"server": map[string]interface{}{
			"address":  h.config.ServerAddress,
			"logLevel": h.config.LogLevel,
		},
	}

	// Autenticação
	if h.config.AuthConfig != nil {
		authStatus := map[string]interface{}{
			"enabled": h.config.AuthConfig.Enabled,
		}
		if h.config.AuthConfig.Enabled {
			methods := make([]map[string]interface{}, 0, len(h.config.AuthConfig.Methods))
			for _, method := range h.config.AuthConfig.Methods {
				methodInfo := map[string]interface{}{
					"type": method.Type,
				}
				if method.JWT != nil {
					methodInfo["jwt"] = map[string]interface{}{
						"validationType": method.JWT.ValidationType,
						"claimsExtraction": map[string]interface{}{
							"tenantId": method.JWT.ClaimsExtraction.TenantID,
							"userId":   method.JWT.ClaimsExtraction.UserID,
							"roles":    method.JWT.ClaimsExtraction.Roles,
						},
					}
				}
				if method.APIKey != nil {
					methodInfo["apiKey"] = map[string]interface{}{
						"headerName": method.APIKey.HeaderName,
						"queryParam": method.APIKey.QueryParam,
					}
				}
				methods = append(methods, methodInfo)
			}
			authStatus["methods"] = methods
		}
		status["authentication"] = authStatus
	}

	// Multitenancy
	if h.config.TenantConfig != nil {
		tenantStatus := map[string]interface{}{
			"enabled": h.config.TenantConfig.Enabled,
		}
		if h.config.TenantConfig.Enabled {
			tenantStatus["identification"] = map[string]interface{}{
				"method":           h.config.TenantConfig.Identification.Method,
				"headerName":       h.config.TenantConfig.Identification.HeaderName,
				"jwtAttribute":     h.config.TenantConfig.Identification.JWTAttribute,
				"subdomainPattern": h.config.TenantConfig.Identification.SubdomainPattern,
				"pathPrefix":       h.config.TenantConfig.Identification.PathPrefix,
			}
			tenantStatus["tenantRequired"] = true
		}
		status["multitenancy"] = tenantStatus
	}

	// Entidades
	if h.config.EntitiesConfig != nil && len(h.config.EntitiesConfig.Entities) > 0 {
		entities := make(map[string]interface{})
		for name, config := range h.config.EntitiesConfig.Entities {
			entities[name] = map[string]interface{}{
				"maxImages":            config.MaxImages,
				"requiredAttributes":   config.RequiredAttributes,
				"allowedAttributes":    config.AllowedAttributes,
				"allowExtraAttributes": config.AllowExtraAttributes,
				"entityIdPattern":      config.EntityIDPattern,
			}
		}
		status["entities"] = entities
	} else if len(h.config.AllowedEntities) > 0 {
		status["entities"] = map[string]interface{}{
			"allowed": h.config.AllowedEntities,
			"legacy":  true,
		}
	}

	// Transformações
	if h.config.Transformations != nil && len(h.config.Transformations.Entities) > 0 {
		transformations := make(map[string]interface{})
		for name, entityTransforms := range h.config.Transformations.Entities {
			transforms := make([]map[string]interface{}, 0, len(entityTransforms.Transformations))
			for _, t := range entityTransforms.Transformations {
				resolutions := make([]map[string]interface{}, 0, len(t.Resolutions))
				for _, r := range t.Resolutions {
					resolutions = append(resolutions, map[string]interface{}{
						"name":    r.Name,
						"width":   r.Width,
						"height":  r.Height,
						"prefix":  r.Prefix,
						"suffix":  r.Suffix,
						"quality": r.Quality,
					})
				}
				transforms = append(transforms, map[string]interface{}{
					"format":      t.Format,
					"naming":      t.Naming,
					"resolutions": resolutions,
				})
			}
			transformations[name] = transforms
		}
		status["transformations"] = transformations
	}

	// Storage
	status["storage"] = map[string]interface{}{
		"region":      h.config.AWSRegion,
		"bucket":      h.config.AWSBucket,
		"endpoint":    h.config.AWSEndpoint,
		"tlsInsecure": h.config.AWSTLSInsecure,
	}

	return status
}
