package config

import (
	"fmt"
	"os"
	"strings"
	"sync"

	"media-service/internal/utils"
)

type Config struct {
	ServerAddress   string
	JWTSecret       string // Deprecated: usar AuthConfig
	AWSRegion       string
	AWSBucket       string
	AWSEndpoint     string
	AWSAccessKey    string
	AWSSecretKey    string
	AWSTLSInsecure  bool
	LogLevel        string
	AllowedEntities []string              // Entidades permitidas para upload (ex: product,sku,banner) - deprecated, usar EntitiesConfig
	Transformations *TransformationConfig // Configuração de transformações por entidade
	EntitiesConfig  *EntitiesConfig       // Configuração dinâmica de validação de entidades
	AuthConfig      *AuthConfig           // Configuração de autenticação
	TenantConfig    *TenantConfig         // Configuração de multitenancy

	// Mutex para acesso thread-safe quando hot-reload estiver ativo
	mu sync.RWMutex
}

func Load() (*Config, error) {
	allowedEntitiesStr := getEnv("ALLOWED_ENTITIES", "")
	allowedEntities := parseAllowedEntities(allowedEntitiesStr)

	// Carregar configurações de transformações
	transformations, err := LoadTransformations()
	if err != nil {
		return nil, fmt.Errorf("erro ao carregar transformações: %w", err)
	}

	// Carregar configurações de entidades
	entitiesConfigPath := getEnv("ENTITIES_CONFIG_PATH", "")
	entitiesConfigJSON := getEnv("ENTITIES_CONFIG", "")
	entitiesConfig, err := LoadEntitiesConfig(entitiesConfigPath, entitiesConfigJSON)
	if err != nil {
		return nil, fmt.Errorf("erro ao carregar configuração de entidades: %w", err)
	}

	// Carregar configuração de autenticação
	authConfigPath := getEnv("AUTH_CONFIG_PATH", "")
	authConfigJSON := getEnv("AUTH_CONFIG", "")
	authConfig, err := LoadAuthConfig(authConfigPath, authConfigJSON)
	if err != nil {
		return nil, fmt.Errorf("erro ao carregar configuração de autenticação: %w", err)
	}

	// Carregar configuração de multitenancy
	tenantConfigPath := getEnv("TENANT_CONFIG_PATH", "")
	tenantConfigJSON := getEnv("TENANT_CONFIG", "")
	tenantConfig, err := LoadTenantConfig(tenantConfigPath, tenantConfigJSON)
	if err != nil {
		return nil, fmt.Errorf("erro ao carregar configuração de tenant: %w", err)
	}

	return &Config{
		ServerAddress:   getEnv("SERVER_ADDRESS", ":8080"),
		JWTSecret:       getEnv("JWT_SECRET", ""), // Deprecated: manter para compatibilidade
		AWSRegion:       getEnv("AWS_REGION", "us-east-1"),
		AWSBucket:       getEnv("AWS_BUCKET", ""),
		AWSEndpoint:     getEnv("AWS_ENDPOINT", ""),
		AWSAccessKey:    getEnv("AWS_ACCESS_KEY_ID", ""),
		AWSSecretKey:    getEnv("AWS_SECRET_ACCESS_KEY", ""),
		AWSTLSInsecure:  getEnvBool("AWS_TLS_INSECURE", false),
		LogLevel:        getEnv("LOG_LEVEL", "info"),
		AllowedEntities: allowedEntities,
		Transformations: transformations,
		EntitiesConfig:  entitiesConfig,
		AuthConfig:      authConfig,
		TenantConfig:    tenantConfig,
	}, nil
}

func parseAllowedEntities(entitiesStr string) []string {
	if entitiesStr == "" {
		return []string{"product"} // default
	}
	entities := strings.Split(entitiesStr, ",")
	var result []string
	for _, e := range entities {
		normalized := utils.NormalizeString(e)
		if normalized != "" {
			result = append(result, normalized)
		}
	}
	if len(result) == 0 {
		return []string{"product"} // fallback
	}
	return result
}

// IsEntityAllowed verifica se uma entidade é permitida
// Usa EntitiesConfig se disponível, senão usa AllowedEntities (deprecated)
// Thread-safe quando usado com ConfigWatcher
func (c *Config) IsEntityAllowed(entity string) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()

	entity = utils.NormalizeString(entity)

	// Se temos EntitiesConfig, usar ele
	if c.EntitiesConfig != nil {
		_, err := c.EntitiesConfig.GetEntityConfig(entity)
		return err == nil
	}

	// Fallback para AllowedEntities (deprecated)
	for _, allowed := range c.AllowedEntities {
		if allowed == entity {
			return true
		}
	}
	return false
}

// GetTransformations retorna as transformações de forma thread-safe
func (c *Config) GetTransformations(entity string) []Transformation {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if c.Transformations == nil {
		return nil
	}
	entity = utils.NormalizeString(entity)
	if entityConfig, ok := c.Transformations.Entities[entity]; ok {
		return entityConfig.Transformations
	}
	return nil
}

// HasTransformations verifica se uma entidade tem transformações de forma thread-safe
func (c *Config) HasTransformations(entity string) bool {
	transformations := c.GetTransformations(entity)
	return len(transformations) > 0
}

// GetEntitiesConfig retorna a configuração de entidades de forma thread-safe
func (c *Config) GetEntitiesConfig() *EntitiesConfig {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.EntitiesConfig
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		return value == "true" || value == "1" || value == "yes"
	}
	return defaultValue
}
