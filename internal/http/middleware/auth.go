package middleware

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"media-service/internal/config"
)

// Tipos para chaves do contexto (evita colisões)
type contextKey string

const (
	TenantIDKey contextKey = "tenant_id"
	UserIDKey   contextKey = "user_id"
	RolesKey    contextKey = "roles"
)

// AuthMiddleware cria um middleware que valida autenticação e extrai tenant
func AuthMiddleware(cfg *config.Config) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()

			// 1. Validar autenticação (se habilitada)
			if cfg.AuthConfig != nil && cfg.AuthConfig.Enabled {
				userID, roles, err := validateAuth(r, cfg)
				if err != nil {
					writeErrorResponse(w, http.StatusUnauthorized, err.Error())
					return
				}

				// Adicionar userID e roles ao contexto
				if userID != "" {
					ctx = context.WithValue(ctx, UserIDKey, userID)
				}
				if len(roles) > 0 {
					ctx = context.WithValue(ctx, RolesKey, roles)
				}
			}

			// 2. Extrair e validar tenant (se habilitado)
			if cfg.TenantConfig != nil && cfg.TenantConfig.Enabled {
				tenantID, err := extractAndValidateTenant(r, cfg, ctx)
				if err != nil {
					writeErrorResponse(w, http.StatusBadRequest, err.Error())
					return
				}

				// Se tenant habilitado, ele é obrigatório
				if tenantID == "" {
					writeErrorResponse(w, http.StatusBadRequest, "tenant é obrigatório quando multitenancy está habilitado")
					return
				}

				// Adicionar tenantID ao contexto
				ctx = context.WithValue(ctx, TenantIDKey, tenantID)
			}

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// validateAuth valida a autenticação conforme a configuração
func validateAuth(r *http.Request, cfg *config.Config) (userID string, roles []string, err error) {
	if cfg.AuthConfig == nil || !cfg.AuthConfig.Enabled || len(cfg.AuthConfig.Methods) == 0 {
		return "", nil, nil // Autenticação desabilitada
	}

	// Tentar cada método de autenticação configurado
	for _, method := range cfg.AuthConfig.Methods {
		switch method.Type {
		case "jwt":
			if method.JWT != nil {
				uid, rls, err := validateJWT(r, method.JWT)
				if err == nil {
					return uid, rls, nil
				}
				// Se falhar, tentar próximo método
			}
		case "api_key":
			if method.APIKey != nil {
				if err := validateAPIKey(r, method.APIKey); err == nil {
					return "", nil, nil // API Key válida
				}
			}
		// TODO: Implementar outros métodos (OAuth2, etc.)
		}
	}

	return "", nil, fmt.Errorf("autenticação falhou: nenhum método válido encontrado")
}

// validateJWT valida um token JWT (mockado por enquanto)
func validateJWT(r *http.Request, jwtConfig *config.JWTConfig) (userID string, roles []string, err error) {
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		return "", nil, fmt.Errorf("Authorization header required")
	}

	parts := strings.Split(authHeader, " ")
	if len(parts) != 2 || parts[0] != "Bearer" {
		return "", nil, fmt.Errorf("invalid authorization header format")
	}

	_ = parts[1] // token - será usado na implementação real

	// TODO: Implementar validação JWT real conforme validationType
	// Por enquanto, mockado para desenvolvimento
	// Se validationType = "secret", validar com secret
	// Se validationType = "jwks_url", buscar JWKS e validar
	// Se validationType = "public_key", validar com chave pública
	// Se validationType = "certificate_file", validar com certificado

	// TODO: Implementar validação JWT real conforme validationType
	// Por enquanto, mockado para desenvolvimento
	// Em produção, isso viria da decodificação do JWT baseado no validationType:
	// - "secret": validar com HMAC usando secret
	// - "jwks_url": buscar JWKS e validar assinatura
	// - "public_key": validar com chave pública RSA/ECDSA
	// - "certificate_file": validar com certificado

	// Mock: extrair claims do token (por enquanto retorna valores mockados)
	// Em produção, isso viria da decodificação do JWT
	claims := map[string]interface{}{
		"tenant_id": "tenant-1",
		"user_id":   "user-1",
		"roles":     []string{"admin"},
	}

	// Extrair userID se configurado
	if jwtConfig.ClaimsExtraction.UserID != "" {
		if uid, ok := claims[jwtConfig.ClaimsExtraction.UserID].(string); ok {
			userID = uid
		}
	}

	// Extrair roles se configurado
	if jwtConfig.ClaimsExtraction.Roles != "" {
		if rls, ok := claims[jwtConfig.ClaimsExtraction.Roles].([]string); ok {
			roles = rls
		} else if rlsStr, ok := claims[jwtConfig.ClaimsExtraction.Roles].(string); ok {
			// Se roles vier como string separada por vírgula
			roles = strings.Split(rlsStr, ",")
		}
	}

	// Armazenar claims no request para uso posterior na extração de tenant
	// Usamos um header customizado temporário para passar dados entre funções do middleware
	r.Header.Set("X-JWT-Claims", encodeClaims(claims))

	return userID, roles, nil
}

// validateAPIKey valida uma API Key (mockado por enquanto)
func validateAPIKey(r *http.Request, apiKeyConfig *config.APIKeyConfig) error {
	// Tentar header primeiro
	if apiKeyConfig.HeaderName != "" {
		apiKey := r.Header.Get(apiKeyConfig.HeaderName)
		if apiKey != "" {
			// TODO: Validar API Key (banco de dados, arquivo, etc.)
			// Por enquanto, aceita qualquer valor não vazio
			if apiKey != "" {
				return nil
			}
		}
	}

	// Tentar query parameter
	if apiKeyConfig.QueryParam != "" {
		apiKey := r.URL.Query().Get(apiKeyConfig.QueryParam)
		if apiKey != "" {
			// TODO: Validar API Key
			if apiKey != "" {
				return nil
			}
		}
	}

	return fmt.Errorf("API key not found")
}

// extractAndValidateTenant extrai e valida o tenant conforme a configuração
func extractAndValidateTenant(r *http.Request, cfg *config.Config, ctx context.Context) (string, error) {
	if cfg.TenantConfig == nil || !cfg.TenantConfig.Enabled {
		// Se multitenancy desabilitado, não extrair tenant
		return "", nil
	}

	ident := cfg.TenantConfig.Identification
	var tenantID string

	switch ident.Method {
	case "header":
		if ident.HeaderName == "" {
			return "", fmt.Errorf("headerName não configurado para método 'header'")
		}
		tenantID = r.Header.Get(ident.HeaderName)

	case "jwt":
		if ident.JWTAttribute == "" {
			return "", fmt.Errorf("jwtAttribute não configurado para método 'jwt'")
		}
		// Tentar extrair do JWT claims (armazenado no header pelo validateJWT)
		claimsStr := r.Header.Get("X-JWT-Claims")
		if claimsStr != "" {
			claims := decodeClaims(claimsStr)
			if tid, ok := claims[ident.JWTAttribute].(string); ok {
				tenantID = tid
			}
		}
		// Se não encontrou no JWT, tentar do contexto (caso já tenha sido extraído)
		if tenantID == "" {
			if tid, ok := ctx.Value("jwt_tenant_id").(string); ok {
				tenantID = tid
			}
		}

	case "subdomain":
		if ident.SubdomainPattern == "" {
			return "", fmt.Errorf("subdomainPattern não configurado para método 'subdomain'")
		}
		host := r.Host
		// TODO: Implementar extração de tenant do subdomain
		// Exemplo: tenant.example.com -> tenant
		tenantID = extractFromSubdomain(host, ident.SubdomainPattern)

	case "path":
		if ident.PathPrefix == "" {
			return "", fmt.Errorf("pathPrefix não configurado para método 'path'")
		}
		// TODO: Implementar extração de tenant do path
		// Exemplo: /tenants/tenant-1/media -> tenant-1
		tenantID = extractFromPath(r.URL.Path, ident.PathPrefix)

	default:
		return "", fmt.Errorf("método de identificação de tenant inválido: %s", ident.Method)
	}

	// Validar tenant: se habilitado e tenant não informado, retornar erro
	if cfg.TenantConfig.Enabled {
		if tenantID == "" {
			return "", fmt.Errorf("tenant é obrigatório quando multitenancy está habilitado")
		}
	}

	return tenantID, nil
}

// extractFromSubdomain extrai tenant do subdomain (mockado)
func extractFromSubdomain(host, pattern string) string {
	// TODO: Implementar extração real do subdomain
	// Por enquanto retorna vazio
	return ""
}

// extractFromPath extrai tenant do path (mockado)
func extractFromPath(path, prefix string) string {
	// TODO: Implementar extração real do path
	// Por enquanto retorna vazio
	return ""
}

// encodeClaims codifica claims para string (temporário, para passar entre middlewares)
func encodeClaims(claims map[string]interface{}) string {
	data, _ := json.Marshal(claims)
	return string(data)
}

// decodeClaims decodifica claims de string
func decodeClaims(claimsStr string) map[string]interface{} {
	var claims map[string]interface{}
	json.Unmarshal([]byte(claimsStr), &claims)
	return claims
}

// GetTenantIDFromContext extrai o tenantID do contexto
func GetTenantIDFromContext(ctx context.Context) string {
	if tenantID, ok := ctx.Value(TenantIDKey).(string); ok {
		return tenantID
	}
	return "" // Não retornar default aqui, deixar o middleware decidir
}

// GetUserIDFromContext extrai o userID do contexto
func GetUserIDFromContext(ctx context.Context) string {
	if userID, ok := ctx.Value(UserIDKey).(string); ok {
		return userID
	}
	return ""
}

// GetRolesFromContext extrai os roles do contexto
func GetRolesFromContext(ctx context.Context) []string {
	if roles, ok := ctx.Value(RolesKey).([]string); ok {
		return roles
	}
	return nil
}

// writeErrorResponse escreve uma resposta de erro JSON
func writeErrorResponse(w http.ResponseWriter, statusCode int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(map[string]string{
		"error": message,
	})
}

