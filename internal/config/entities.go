package config

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strings"

	"media-service/internal/utils"
)

// EntityConfig define a configuração de validação para uma entidade
type EntityConfig struct {
	RequiredAttributes    []string          `json:"requiredAttributes"`    // Atributos obrigatórios
	AllowedAttributes    []string          `json:"allowedAttributes"`     // Atributos permitidos
	AllowExtraAttributes bool              `json:"allowExtraAttributes"`   // Se permite atributos além dos permitidos
	EntityIDPattern      string            `json:"entityIdPattern"`        // Regex para validar o ID da entidade
	MaxImages            int               `json:"maxImages"`              // Número máximo de imagens por requisição
	EntityIDType         string            `json:"entityIdType,omitempty"` // "numeric" ou "alphanumeric" (deprecated, usar pattern)
	
	// Campos otimizados (pre-compilados)
	entityIDRegex        *regexp.Regexp    // Regex compilado para validação de EntityID
	requiredAttrsMap     map[string]bool   // Map para lookup O(1) de atributos obrigatórios
	allowedAttrsMap      map[string]bool   // Map para lookup O(1) de atributos permitidos
}

// EntitiesConfig define as configurações de todas as entidades
type EntitiesConfig struct {
	Entities map[string]EntityConfig `json:"entities"`
}

// GetEntityConfig retorna a configuração de uma entidade específica
func (c *EntitiesConfig) GetEntityConfig(entity string) (*EntityConfig, error) {
	entity = utils.NormalizeString(entity)
	config, exists := c.Entities[entity]
	if !exists {
		return nil, fmt.Errorf("entidade '%s' não encontrada na configuração", entity)
	}
	return &config, nil
}

// ValidateEntityID valida o ID da entidade usando o padrão regex configurado
// Usa regex pré-compilado para melhor performance
func (ec *EntityConfig) ValidateEntityID(entityID string) error {
	if entityID == "" {
		return fmt.Errorf("entityId obrigatório")
	}

	if ec.entityIDRegex == nil {
		// Se não houver padrão ou regex não compilado, aceitar qualquer string não vazia
		return nil
	}

	if !ec.entityIDRegex.MatchString(entityID) {
		return fmt.Errorf("entityId '%s' não corresponde ao padrão esperado: %s", entityID, ec.EntityIDPattern)
	}

	return nil
}

// ValidateAttribute valida se um atributo é permitido e se é obrigatório
// Usa maps pré-compilados para lookup O(1) ao invés de loops O(n)
func (ec *EntityConfig) ValidateAttribute(attrName string, value string, isRequired bool) error {
	// Normalizar nome do atributo para lowercase para comparação case-insensitive
	attrNameLower := utils.NormalizeString(attrName)
	
	// Verificar se é obrigatório
	if isRequired && value == "" {
		return fmt.Errorf("atributo '%s' é obrigatório", attrName)
	}

	// Verificar se está na lista de obrigatórios (usando map para O(1))
	isRequiredAttr := ec.requiredAttrsMap != nil && ec.requiredAttrsMap[attrNameLower]
	
	// Verificar se está na lista de permitidos (usando map para O(1))
	isAllowed := ec.allowedAttrsMap != nil && ec.allowedAttrsMap[attrNameLower]

	// Se não está na lista de permitidos e não permite extras, erro
	if !isAllowed && !ec.AllowExtraAttributes && !isRequiredAttr {
		// Atributos obrigatórios são sempre permitidos mesmo que não estejam na lista de allowed
		return fmt.Errorf("atributo '%s' não é permitido para esta entidade", attrName)
	}

	return nil
}

// LoadEntitiesConfig carrega a configuração de entidades de um arquivo JSON ou variável de ambiente
func LoadEntitiesConfig(configPath, configJSON string) (*EntitiesConfig, error) {
	// Tentar carregar de arquivo primeiro
	if configPath != "" {
		return loadEntitiesConfigFromFile(configPath)
	}

	// Tentar carregar de variável de ambiente JSON
	if configJSON != "" {
		return loadEntitiesConfigFromJSON(configJSON)
	}

	// Retornar configuração padrão
	return getDefaultEntitiesConfig(), nil
}

func loadEntitiesConfigFromFile(path string) (*EntitiesConfig, error) {
	absPath := utils.ResolveConfigPath(path)
	if absPath == "" {
		return nil, fmt.Errorf("arquivo de configuração de entidades não encontrado: %s", path)
	}

	data, err := os.ReadFile(absPath)
	if err != nil {
		return nil, fmt.Errorf("erro ao ler arquivo de configuração de entidades: %w", err)
	}

	return loadEntitiesConfigFromJSON(string(data))
}

func loadEntitiesConfigFromJSON(jsonStr string) (*EntitiesConfig, error) {
	var config EntitiesConfig
	if err := json.Unmarshal([]byte(jsonStr), &config); err != nil {
		return nil, fmt.Errorf("erro ao parsear JSON de configuração de entidades: %w", err)
	}

	// Normalizar nomes de entidades para lowercase e otimizar configurações
	normalized := make(map[string]EntityConfig)
	for entity, entityConfig := range config.Entities {
		entityLower := strings.ToLower(entity)
		
		// Otimizar: compilar regex uma vez
		if entityConfig.EntityIDPattern != "" {
			compiledRegex, err := regexp.Compile(entityConfig.EntityIDPattern)
			if err != nil {
				return nil, fmt.Errorf("erro ao compilar regex para entidade '%s': %w", entity, err)
			}
			entityConfig.entityIDRegex = compiledRegex
		}
		
		// Otimizar: converter slices para maps para lookup O(1)
		entityConfig.requiredAttrsMap = make(map[string]bool)
		for _, attr := range entityConfig.RequiredAttributes {
			entityConfig.requiredAttrsMap[utils.NormalizeString(attr)] = true
		}
		
		entityConfig.allowedAttrsMap = make(map[string]bool)
		for _, attr := range entityConfig.AllowedAttributes {
			entityConfig.allowedAttrsMap[utils.NormalizeString(attr)] = true
		}
		
		normalized[entityLower] = entityConfig
	}
	config.Entities = normalized

	return &config, nil
}

// getDefaultEntitiesConfig retorna uma configuração padrão
func getDefaultEntitiesConfig() *EntitiesConfig {
	// Compilar regex e criar maps para a configuração padrão
	productConfig := EntityConfig{
		RequiredAttributes:    []string{"type", "file"},
		AllowedAttributes:    []string{"type", "file", "label", "order", "idAtributoSimples"},
		AllowExtraAttributes: true,
		EntityIDPattern:      `^\d+$`, // Apenas numérico por padrão
		MaxImages:            10,
	}
	
	// Compilar regex
	productConfig.entityIDRegex, _ = regexp.Compile(productConfig.EntityIDPattern)
	
	// Criar maps para lookup O(1)
	productConfig.requiredAttrsMap = map[string]bool{
		"type": true,
		"file": true,
	}
	
	productConfig.allowedAttrsMap = map[string]bool{
		"type":              true,
		"file":              true,
		"label":             true,
		"order":             true,
		"idatributosimples": true,
	}
	
	return &EntitiesConfig{
		Entities: map[string]EntityConfig{
			"product": productConfig,
		},
	}
}

