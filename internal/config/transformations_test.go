package config

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBuildTransformedFilename(t *testing.T) {
	tests := []struct {
		name           string
		transformation Transformation
		resolution     Resolution
		originalFile   string
		contentHash    string
		expected       string
	}{
		{
			name: "com hash como sufixo",
			transformation: Transformation{
				Format: "webp",
				Naming: "{prefix}{filename}-{hash}.{format}",
			},
			resolution: Resolution{
				Width:  1920,
				Height: 1080,
				Name:   "large",
				Prefix: "1-",
			},
			originalFile: "imagem.jpg",
			contentHash:  "a1b2c3d4e5f6",
			expected:     "1-imagem-a1b2c3d4e5f6.webp",
		},
		{
			name: "com hash como prefixo",
			transformation: Transformation{
				Format: "webp",
				Naming: "{hash}-{filename}.{format}",
			},
			resolution: Resolution{
				Width:  800,
				Height: 600,
				Name:   "medium",
			},
			originalFile: "foto.jpg",
			contentHash:  "f6e5d4c3b2a1",
			expected:     "f6e5d4c3b2a1-foto.webp",
		},
		{
			name: "com hash no meio",
			transformation: Transformation{
				Format: "webp",
				Naming: "{filename}-{hash}-{resolution}.{format}",
			},
			resolution: Resolution{
				Width:  400,
				Height: 300,
				Name:   "small",
			},
			originalFile: "produto.jpg",
			contentHash:  "123456789abc",
			expected:     "produto-123456789abc-small.webp",
		},
		{
			name: "sem hash (wildcard removido)",
			transformation: Transformation{
				Format: "webp",
				Naming: "{prefix}{filename}-{hash}.{format}",
			},
			resolution: Resolution{
				Width:  1920,
				Height: 1080,
				Name:   "large",
				Prefix: "1-",
			},
			originalFile: "imagem.jpg",
			contentHash:  "",
			expected:     "1-imagem-.webp",
		},
		{
			name: "com cachebust (alias de hash)",
			transformation: Transformation{
				Format: "webp",
				Naming: "{prefix}{filename}-{cachebust}.{format}",
			},
			resolution: Resolution{
				Width:  1920,
				Height: 1080,
				Name:   "large",
				Prefix: "1-",
			},
			originalFile: "imagem.jpg",
			contentHash:  "a1b2c3d4e5f6",
			expected:     "1-imagem-a1b2c3d4e5f6.webp",
		},
		{
			name: "com todos os wildcards",
			transformation: Transformation{
				Format: "webp",
				Naming: "{prefix}{filename}-{width}x{height}-{hash}.{format}",
			},
			resolution: Resolution{
				Width:  1920,
				Height: 1080,
				Name:   "large",
				Prefix: "1-",
			},
			originalFile: "imagem.jpg",
			contentHash:  "a1b2c3d4e5f6",
			expected:     "1-imagem-1920x1080-a1b2c3d4e5f6.webp",
		},
		{
			name: "com suffix",
			transformation: Transformation{
				Format: "webp",
				Naming: "{filename}{suffix}-{hash}.{format}",
			},
			resolution: Resolution{
				Width:  800,
				Height: 800,
				Name:   "square",
				Suffix: "-square",
			},
			originalFile: "foto.jpg",
			contentHash:  "abc123def456",
			expected:     "foto-square-abc123def456.webp",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.transformation.BuildTransformedFilename(
				tt.originalFile,
				tt.resolution,
				tt.contentHash,
			)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestLoadTransformationsConfig(t *testing.T) {
	tests := []struct {
		name        string
		configJSON  string
		expectError bool
		validate    func(t *testing.T, cfg *TransformationConfig)
	}{
		{
			name: "configuração válida",
			configJSON: `{
				"entities": {
					"product": {
						"transformations": [
							{
								"format": "webp",
								"naming": "{prefix}{filename}-{hash}.{format}",
								"resolutions": [
									{
										"width": 1920,
										"height": 1080,
										"name": "large",
										"prefix": "1-",
										"quality": 85
									}
								]
							}
						]
					}
				}
			}`,
			expectError: false,
			validate: func(t *testing.T, cfg *TransformationConfig) {
				require.NotNil(t, cfg)
				require.Contains(t, cfg.Entities, "product")
				product := cfg.Entities["product"]
				require.Len(t, product.Transformations, 1)
				trans := product.Transformations[0]
				assert.Equal(t, "webp", trans.Format)
				assert.Equal(t, "{prefix}{filename}-{hash}.{format}", trans.Naming)
				require.Len(t, trans.Resolutions, 1)
				res := trans.Resolutions[0]
				assert.Equal(t, 1920, res.Width)
				assert.Equal(t, 1080, res.Height)
				assert.Equal(t, "large", res.Name)
				assert.Equal(t, "1-", res.Prefix)
				assert.Equal(t, 85, res.Quality)
			},
		},
		{
			name:        "JSON inválido",
			configJSON:  `{invalid json}`,
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg, err := LoadTransformationsConfigFromJSON(tt.configJSON)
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

// LoadTransformationsConfigFromJSON é um helper para testes
func LoadTransformationsConfigFromJSON(jsonStr string) (*TransformationConfig, error) {
	cfg := &TransformationConfig{}
	if err := json.Unmarshal([]byte(jsonStr), cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}
