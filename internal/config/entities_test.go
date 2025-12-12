package config

import (
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEntityConfig_ValidateEntityID(t *testing.T) {
	tests := []struct {
		name        string
		config      EntityConfig
		entityID    string
		expectError bool
		errorMsg    string
	}{
		{
			name: "ID numérico válido",
			config: EntityConfig{
				EntityIDPattern: `^\d+$`,
			},
			entityID:    "123",
			expectError: false,
		},
		{
			name: "ID numérico inválido",
			config: EntityConfig{
				EntityIDPattern: `^\d+$`,
			},
			entityID:    "abc",
			expectError: true,
		},
		{
			name: "ID alfanumérico válido",
			config: EntityConfig{
				EntityIDPattern: `^[A-Z0-9-]+$`,
			},
			entityID:    "SKU-123-ABC",
			expectError: false,
		},
		{
			name: "ID alfanumérico inválido",
			config: EntityConfig{
				EntityIDPattern: `^[A-Z0-9-]+$`,
			},
			entityID:    "sku-123-abc",
			expectError: true,
		},
		{
			name: "ID vazio",
			config: EntityConfig{
				EntityIDPattern: `^\d+$`,
			},
			entityID:    "",
			expectError: true,
			errorMsg:    "entityId obrigatório",
		},
		{
			name: "padrão não configurado (aceita qualquer coisa)",
			config: EntityConfig{
				EntityIDPattern: "",
			},
			entityID:    "qualquer-coisa",
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Compilar regex se necessário (simular otimização)
			if tt.config.EntityIDPattern != "" {
				compiled, err := regexp.Compile(tt.config.EntityIDPattern)
				require.NoError(t, err)
				tt.config.entityIDRegex = compiled
			}

			err := tt.config.ValidateEntityID(tt.entityID)
			if tt.expectError {
				assert.Error(t, err)
				if tt.errorMsg != "" {
					assert.Contains(t, err.Error(), tt.errorMsg)
				}
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestEntityConfig_ValidateAttribute(t *testing.T) {
	tests := []struct {
		name        string
		config      EntityConfig
		attrKey     string
		attrValue   string
		isRequired  bool
		expectError bool
	}{
		{
			name: "atributo obrigatório presente",
			config: EntityConfig{
				RequiredAttributes: []string{"type"},
			},
			attrKey:     "type",
			attrValue:   "image",
			isRequired:  true,
			expectError: false,
		},
		{
			name: "atributo obrigatório vazio",
			config: EntityConfig{
				RequiredAttributes: []string{"type"},
			},
			attrKey:     "type",
			attrValue:   "",
			isRequired:  true,
			expectError: true,
		},
		{
			name: "atributo permitido",
			config: EntityConfig{
				AllowedAttributes: []string{"type", "order"},
			},
			attrKey:     "order",
			attrValue:   "1",
			isRequired:  false,
			expectError: false,
		},
		{
			name: "atributo extra permitido",
			config: EntityConfig{
				AllowedAttributes:    []string{"type", "order"},
				AllowExtraAttributes: true,
			},
			attrKey:     "custom",
			attrValue:   "value",
			isRequired:  false,
			expectError: false,
		},
		{
			name: "atributo extra não permitido",
			config: EntityConfig{
				AllowedAttributes:    []string{"type", "order"},
				AllowExtraAttributes: false,
			},
			attrKey:     "custom",
			attrValue:   "value",
			isRequired:  false,
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Otimizar config (simular o que acontece no LoadEntitiesConfig)
			tt.config.requiredAttrsMap = make(map[string]bool)
			for _, attr := range tt.config.RequiredAttributes {
				tt.config.requiredAttrsMap[strings.ToLower(attr)] = true
			}
			tt.config.allowedAttrsMap = make(map[string]bool)
			for _, attr := range tt.config.AllowedAttributes {
				tt.config.allowedAttrsMap[strings.ToLower(attr)] = true
			}

			err := tt.config.ValidateAttribute(tt.attrKey, tt.attrValue, tt.isRequired)
			if tt.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestEntitiesConfig_GetEntityConfig(t *testing.T) {
	config := &EntitiesConfig{
		Entities: map[string]EntityConfig{
			"product": {
				EntityIDPattern: `^\d+$`,
				MaxImages:       10,
			},
			"sku": {
				EntityIDPattern: `^[A-Z0-9-]+$`,
				MaxImages:       5,
			},
		},
	}

	tests := []struct {
		name        string
		entity      string
		expectError bool
		validate    func(t *testing.T, cfg *EntityConfig)
	}{
		{
			name:        "entidade existente",
			entity:      "product",
			expectError: false,
			validate: func(t *testing.T, cfg *EntityConfig) {
				assert.NotNil(t, cfg)
				assert.Equal(t, 10, cfg.MaxImages)
			},
		},
		{
			name:        "entidade não existente",
			entity:      "banner",
			expectError: true,
		},
		{
			name:        "entidade case-insensitive",
			entity:      "PRODUCT",
			expectError: false,
			validate: func(t *testing.T, cfg *EntityConfig) {
				assert.NotNil(t, cfg)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg, err := config.GetEntityConfig(tt.entity)
			if tt.expectError {
				assert.Error(t, err)
				assert.Nil(t, cfg)
			} else {
				assert.NoError(t, err)
				if tt.validate != nil {
					tt.validate(t, cfg)
				}
			}
		})
	}
}

func TestEntityConfig_Optimization(t *testing.T) {
	// Testar que a otimização acontece durante o carregamento
	configJSON := `{
		"entities": {
			"product": {
				"requiredAttributes": ["type", "order"],
				"allowedAttributes": ["type", "order", "label"],
				"entityIdPattern": "^\\d+$",
				"allowExtraAttributes": false,
				"maxImages": 10
			}
		}
	}`

	config, err := loadEntitiesConfigFromJSON(configJSON)
	require.NoError(t, err)
	require.NotNil(t, config)

	productConfig, err := config.GetEntityConfig("product")
	require.NoError(t, err)

	// Verificar se os maps foram criados durante o carregamento
	require.NotNil(t, productConfig.requiredAttrsMap)
	require.NotNil(t, productConfig.allowedAttrsMap)
	require.NotNil(t, productConfig.entityIDRegex)

	// Verificar se os atributos estão nos maps
	assert.True(t, productConfig.requiredAttrsMap["type"])
	assert.True(t, productConfig.requiredAttrsMap["order"])
	assert.True(t, productConfig.allowedAttrsMap["type"])
	assert.True(t, productConfig.allowedAttrsMap["order"])
	assert.True(t, productConfig.allowedAttrsMap["label"])

	// Verificar se o regex foi compilado
	assert.NotNil(t, productConfig.entityIDRegex)
}
