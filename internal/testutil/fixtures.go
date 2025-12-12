package testutil

import (
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"

	"media-service/internal/config"
)

// CreateTestImage cria uma imagem de teste em memória
func CreateTestImage(width, height int, format string) ([]byte, error) {
	img := image.NewRGBA(image.Rect(0, 0, width, height))

	// Preencher com um padrão simples
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			img.Set(x, y, color.RGBA{
				R: uint8((x + y) % 256),
				G: uint8((x * 2) % 256),
				B: uint8((y * 2) % 256),
				A: 255,
			})
		}
	}

	var buf bytes.Buffer
	var err error

	switch format {
	case "jpg", "jpeg":
		err = jpeg.Encode(&buf, img, &jpeg.Options{Quality: 90})
	case "png":
		err = png.Encode(&buf, img)
	default:
		err = jpeg.Encode(&buf, img, &jpeg.Options{Quality: 90})
	}

	if err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

// CreateTestConfig cria uma configuração de teste básica
func CreateTestConfig() *config.Config {
	cfg := &config.Config{
		ServerAddress:   ":8080",
		AWSRegion:       "us-east-1",
		AWSBucket:       "test-bucket",
		AWSEndpoint:     "",
		AWSTLSInsecure:  false,
		AllowedEntities: []string{"product", "sku", "banner"},
		Transformations: CreateTestTransformationsConfig(),
		EntitiesConfig:  CreateTestEntitiesConfig(),
	}

	return cfg
}

// CreateTestTransformationsConfig cria uma configuração de transformações de teste
func CreateTestTransformationsConfig() *config.TransformationConfig {
	return &config.TransformationConfig{
		Entities: map[string]config.EntityTransformations{
			"product": {
				Transformations: []config.Transformation{
					{
						Format: "webp",
						Naming: "{prefix}{filename}-{hash}.{format}",
						Resolutions: []config.Resolution{
							{
								Width:   1920,
								Height:  1080,
								Name:    "large",
								Prefix:  "1-",
								Quality: 85,
							},
							{
								Width:   800,
								Height:  600,
								Name:    "medium",
								Prefix:  "2-",
								Quality: 80,
							},
						},
					},
				},
			},
			"sku": {
				Transformations: []config.Transformation{
					{
						Format: "webp",
						Naming: "{filename}{suffix}-{hash}.{format}",
						Resolutions: []config.Resolution{
							{
								Width:   800,
								Height:  800,
								Name:    "square",
								Suffix:  "-square",
								Quality: 85,
							},
						},
					},
				},
			},
		},
	}
}

// CreateTestEntitiesConfig cria uma configuração de entidades de teste
// As configurações são otimizadas (regex compilado, maps criados) via LoadEntitiesConfig
func CreateTestEntitiesConfig() *config.EntitiesConfig {
	// Usar LoadEntitiesConfig com JSON para garantir que as otimizações sejam aplicadas
	jsonConfig := `{
		"entities": {
			"product": {
				"requiredAttributes": ["type"],
				"allowedAttributes": ["type", "order", "label"],
				"allowExtraAttributes": true,
				"entityIdPattern": "^\\d+$",
				"maxImages": 10
			},
			"sku": {
				"requiredAttributes": ["type"],
				"allowedAttributes": ["type", "order"],
				"allowExtraAttributes": false,
				"entityIdPattern": "^[A-Z0-9-]+$",
				"maxImages": 5
			}
		}
	}`

	cfg, err := config.LoadEntitiesConfig("", jsonConfig)
	if err != nil {
		// Fallback: retornar config básica sem otimizações (não ideal, mas funcional)
		return &config.EntitiesConfig{
			Entities: map[string]config.EntityConfig{
				"product": {
					RequiredAttributes:   []string{"type"},
					AllowedAttributes:    []string{"type", "order", "label"},
					AllowExtraAttributes: true,
					EntityIDPattern:      `^\d+$`,
					MaxImages:            10,
				},
				"sku": {
					RequiredAttributes:   []string{"type"},
					AllowedAttributes:    []string{"type", "order"},
					AllowExtraAttributes: false,
					EntityIDPattern:      `^[A-Z0-9-]+$`,
					MaxImages:            5,
				},
			},
		}
	}
	return cfg
}

// WriteTestConfigFile escreve um arquivo de configuração temporário
func WriteTestConfigFile(dir, filename string, data interface{}) (string, error) {
	filePath := filepath.Join(dir, filename)

	file, err := os.Create(filePath)
	if err != nil {
		return "", err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(data); err != nil {
		return "", err
	}

	return filePath, nil
}

// CreateTestImageFile cria um arquivo de imagem temporário para testes
func CreateTestImageFile(dir, filename string, width, height int, format string) (string, error) {
	imgData, err := CreateTestImage(width, height, format)
	if err != nil {
		return "", err
	}

	filePath := filepath.Join(dir, filename)
	if err := os.WriteFile(filePath, imgData, 0644); err != nil {
		return "", err
	}

	return filePath, nil
}
