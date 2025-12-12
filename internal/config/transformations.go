package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"media-service/internal/utils"
)

// TransformationConfig representa a configuração de transformações por entidade
type TransformationConfig struct {
	Entities map[string]EntityTransformations `json:"entities"`
}

// EntityTransformations define as transformações para uma entidade específica
type EntityTransformations struct {
	Transformations []Transformation `json:"transformations"`
}

// Transformation define uma transformação de imagem
type Transformation struct {
	Format      string       `json:"format"`      // webp, jpg, png, etc.
	Resolutions []Resolution `json:"resolutions"` // Lista de resoluções
	Naming      string       `json:"naming"`      // Padrão de nomenclatura com curingas
}

// Resolution define uma resolução específica
type Resolution struct {
	Width   int    `json:"width"`
	Height  int    `json:"height"`
	Name    string `json:"name"`    // Nome da resolução (ex: "large", "medium", "small")
	Prefix  string `json:"prefix"`  // Prefixo opcional (ex: "1-", "2-")
	Suffix  string `json:"suffix"`  // Sufixo opcional (ex: "-large", "-medium")
	Quality int    `json:"quality"` // Qualidade (1-100, para formatos com compressão)
}

// BuildTransformedFilename constrói o nome do arquivo transformado baseado no padrão de nomenclatura
// contentHash é opcional e usado para cache busting (pode ser vazio)
func (t *Transformation) BuildTransformedFilename(originalFilename string, resolution Resolution, contentHash string) string {
	ext := filepath.Ext(originalFilename)
	baseName := strings.TrimSuffix(originalFilename, ext)

	// Substituir curingas no padrão de nomenclatura
	filename := t.Naming
	filename = strings.ReplaceAll(filename, "{filename}", baseName)
	filename = strings.ReplaceAll(filename, "{resolution}", resolution.Name)
	filename = strings.ReplaceAll(filename, "{width}", fmt.Sprintf("%d", resolution.Width))
	filename = strings.ReplaceAll(filename, "{height}", fmt.Sprintf("%d", resolution.Height))

	// Substituir prefixo e sufixo (mesmo que vazios, substitui para evitar curingas literais)
	if resolution.Prefix != "" {
		filename = strings.ReplaceAll(filename, "{prefix}", resolution.Prefix)
	} else {
		filename = strings.ReplaceAll(filename, "{prefix}", "")
	}

	if resolution.Suffix != "" {
		filename = strings.ReplaceAll(filename, "{suffix}", resolution.Suffix)
	} else {
		filename = strings.ReplaceAll(filename, "{suffix}", "")
	}

	// Substituir hash/cachebust (para cache busting em CDN)
	if contentHash != "" {
		filename = strings.ReplaceAll(filename, "{hash}", contentHash)
		filename = strings.ReplaceAll(filename, "{cachebust}", contentHash)
	} else {
		// Se não houver hash, remover os wildcards
		filename = strings.ReplaceAll(filename, "{hash}", "")
		filename = strings.ReplaceAll(filename, "{cachebust}", "")
	}

	// Substituir formato (se ainda não foi substituído)
	if t.Format != "" {
		filename = strings.ReplaceAll(filename, "{format}", t.Format)
		// Garantir que a extensão seja do formato especificado
		// Remover qualquer extensão existente e adicionar a do formato
		if currentExt := filepath.Ext(filename); currentExt != "" {
			filename = strings.TrimSuffix(filename, currentExt)
		}
		filename = filename + "." + t.Format
	} else {
		// Se não há formato especificado, manter extensão original se não houver
		if ext != "" && !strings.HasSuffix(filename, ext) {
			// Verificar se já tem alguma extensão
			if filepath.Ext(filename) == "" {
				filename = filename + ext
			}
		}
	}

	return filename
}

// LoadTransformations carrega as transformações de um arquivo JSON ou variável de ambiente
func LoadTransformations() (*TransformationConfig, error) {
	// Tentar carregar de arquivo primeiro
	configPath := os.Getenv("TRANSFORMATIONS_CONFIG_PATH")
	if configPath != "" {
		return loadTransformationsFromFile(configPath)
	}

	// Tentar carregar de variável de ambiente JSON
	configJSON := os.Getenv("TRANSFORMATIONS_CONFIG")
	if configJSON != "" {
		return loadTransformationsFromJSON(configJSON)
	}

	// Retornar configuração vazia (sem transformações)
	return &TransformationConfig{
		Entities: make(map[string]EntityTransformations),
	}, nil
}

func loadTransformationsFromFile(path string) (*TransformationConfig, error) {
	absPath := utils.ResolveConfigPath(path)
	if absPath == "" {
		return nil, fmt.Errorf("arquivo de transformações não encontrado: %s", path)
	}

	data, err := os.ReadFile(absPath)
	if err != nil {
		return nil, fmt.Errorf("erro ao ler arquivo de transformações: %w", err)
	}

	return loadTransformationsFromJSON(string(data))
}

func loadTransformationsFromJSON(jsonStr string) (*TransformationConfig, error) {
	var config TransformationConfig
	if err := json.Unmarshal([]byte(jsonStr), &config); err != nil {
		return nil, fmt.Errorf("erro ao parsear JSON de transformações: %w", err)
	}

	// Normalizar nomes de entidades para lowercase
	normalized := make(map[string]EntityTransformations)
	for key, value := range config.Entities {
		normalized[utils.NormalizeString(key)] = value
	}
	config.Entities = normalized

	return &config, nil
}
