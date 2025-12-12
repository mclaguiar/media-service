package config

import (
	"encoding/json"
	"fmt"
	"os"

	"media-service/internal/utils"
)

// AuthConfig define a configuração de autenticação
type AuthConfig struct {
	Enabled bool `json:"enabled"` // Se a autenticação está habilitada

	// Métodos de autenticação suportados
	Methods []AuthMethod `json:"methods,omitempty"`
}

// AuthMethod define um método de autenticação
type AuthMethod struct {
	Type string `json:"type"` // "jwt", "api_key", "oauth2", etc.

	// Configurações específicas por tipo
	JWT    *JWTConfig    `json:"jwt,omitempty"`
	APIKey *APIKeyConfig `json:"apiKey,omitempty"`
	OAuth2 *OAuth2Config `json:"oauth2,omitempty"`
}

// JWTConfig define a configuração para autenticação JWT
type JWTConfig struct {
	// Validação do token
	ValidationType string `json:"validationType"` // "secret", "public_key", "jwks_url", "certificate_file"

	// Para validationType = "secret"
	Secret string `json:"secret,omitempty"` // Secret compartilhado (HMAC)

	// Para validationType = "public_key"
	PublicKey string `json:"publicKey,omitempty"` // Chave pública RSA/ECDSA (PEM)

	// Para validationType = "jwks_url"
	JWKSUrl      string `json:"jwksUrl,omitempty"`      // URL do serviço JWKS (ex: https://auth.example.com/.well-known/jwks.json)
	JWKSCacheTTL int    `json:"jwksCacheTTL,omitempty"` // TTL do cache do JWKS em segundos (padrão: 3600)

	// Para validationType = "certificate_file"
	CertificateFile string `json:"certificateFile,omitempty"` // Caminho para arquivo de certificado público (PEM)

	// Claims a serem extraídos
	ClaimsExtraction ClaimsExtraction `json:"claimsExtraction"`
}

// ClaimsExtraction define quais claims extrair do JWT
type ClaimsExtraction struct {
	TenantID string `json:"tenantId,omitempty"` // Nome do claim que contém o tenantId (ex: "tenant_id", "sub", "org_id")
	UserID   string `json:"userId,omitempty"`   // Nome do claim que contém o userId (ex: "user_id", "sub")
	Roles    string `json:"roles,omitempty"`    // Nome do claim que contém os roles (ex: "roles", "permissions")
}

// APIKeyConfig define a configuração para autenticação via API Key
type APIKeyConfig struct {
	HeaderName string `json:"headerName"`           // Nome do header (ex: "X-API-Key")
	QueryParam string `json:"queryParam,omitempty"` // Nome do query parameter (ex: "api_key")
	// TODO: Validação da API key (banco de dados, arquivo, etc.)
}

// OAuth2Config define a configuração para autenticação OAuth2
type OAuth2Config struct {
	IssuerURL string `json:"issuerUrl"`          // URL do issuer (ex: https://auth.example.com)
	Audience  string `json:"audience,omitempty"` // Audience esperado
	// TODO: Configurações adicionais de OAuth2
}

// TenantConfig define a configuração de multitenancy
type TenantConfig struct {
	Enabled bool `json:"enabled"` // Se multitenancy está habilitado

	// Método de identificação do tenant
	Identification TenantIdentification `json:"identification"`
}

// TenantIdentification define como o tenant é identificado
type TenantIdentification struct {
	Method string `json:"method"` // "header", "jwt", "subdomain", "path"

	// Para method = "header"
	HeaderName string `json:"headerName,omitempty"` // Nome do header (ex: "X-Tenant-ID", "Tenant-ID")

	// Para method = "jwt"
	JWTAttribute string `json:"jwtAttribute,omitempty"` // Nome do claim/atributo no JWT (ex: "tenant_id", "org_id")

	// Para method = "subdomain"
	SubdomainPattern string `json:"subdomainPattern,omitempty"` // Padrão do subdomain (ex: "{tenant}.example.com")

	// Para method = "path"
	PathPrefix string `json:"pathPrefix,omitempty"` // Prefixo no path (ex: "/tenants/{tenant}/")
}

// LoadAuthConfig carrega a configuração de autenticação
func LoadAuthConfig(configPath, configJSON string) (*AuthConfig, error) {
	if configPath != "" {
		return loadAuthConfigFromFile(configPath)
	}

	if configJSON != "" {
		return loadAuthConfigFromJSON(configJSON)
	}

	// Retornar configuração padrão (autenticação desabilitada)
	return &AuthConfig{
		Enabled: false,
		Methods: []AuthMethod{},
	}, nil
}

// LoadTenantConfig carrega a configuração de multitenancy
func LoadTenantConfig(configPath, configJSON string) (*TenantConfig, error) {
	if configPath != "" {
		return loadTenantConfigFromFile(configPath)
	}

	if configJSON != "" {
		return loadTenantConfigFromJSON(configJSON)
	}

	// Retornar configuração padrão (multitenancy desabilitado)
	return &TenantConfig{
		Enabled: false,
		Identification: TenantIdentification{
			Method: "header",
		},
	}, nil
}

func loadAuthConfigFromFile(path string) (*AuthConfig, error) {
	absPath := utils.ResolveConfigPath(path)
	if absPath == "" {
		return nil, fmt.Errorf("arquivo de configuração de autenticação não encontrado: %s", path)
	}

	data, err := os.ReadFile(absPath)
	if err != nil {
		return nil, fmt.Errorf("erro ao ler arquivo de configuração de autenticação: %w", err)
	}

	return loadAuthConfigFromJSON(string(data))
}

func loadAuthConfigFromJSON(jsonStr string) (*AuthConfig, error) {
	var config AuthConfig
	if err := json.Unmarshal([]byte(jsonStr), &config); err != nil {
		return nil, fmt.Errorf("erro ao parsear JSON de configuração de autenticação: %w", err)
	}

	return &config, nil
}

func loadTenantConfigFromFile(path string) (*TenantConfig, error) {
	absPath := utils.ResolveConfigPath(path)
	if absPath == "" {
		return nil, fmt.Errorf("arquivo de configuração de tenant não encontrado: %s", path)
	}

	data, err := os.ReadFile(absPath)
	if err != nil {
		return nil, fmt.Errorf("erro ao ler arquivo de configuração de tenant: %w", err)
	}

	return loadTenantConfigFromJSON(string(data))
}

func loadTenantConfigFromJSON(jsonStr string) (*TenantConfig, error) {
	var config TenantConfig
	if err := json.Unmarshal([]byte(jsonStr), &config); err != nil {
		return nil, fmt.Errorf("erro ao parsear JSON de configuração de tenant: %w", err)
	}

	return &config, nil
}
