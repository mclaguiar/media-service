package testutil

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"

	"media-service/internal/config"
)

// CreateMultipartRequest cria uma requisição multipart/form-data para testes
func CreateMultipartRequest(method, url string, fields map[string]string, files map[string]string) (*http.Request, error) {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)

	// Adicionar campos de texto
	for key, value := range fields {
		if err := writer.WriteField(key, value); err != nil {
			return nil, err
		}
	}

	// Adicionar arquivos
	for key, filePath := range files {
		file, err := os.Open(filePath)
		if err != nil {
			return nil, fmt.Errorf("erro ao abrir arquivo %s: %w", filePath, err)
		}
		defer file.Close()

		part, err := writer.CreateFormFile(key, filepath.Base(filePath))
		if err != nil {
			return nil, err
		}

		if _, err := io.Copy(part, file); err != nil {
			return nil, err
		}
	}

	if err := writer.Close(); err != nil {
		return nil, err
	}

	req, err := http.NewRequest(method, url, &body)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", writer.FormDataContentType())
	return req, nil
}

// CreateArrayMultipartRequest cria uma requisição multipart com formato de array
func CreateArrayMultipartRequest(method, url string, items []map[string]string, files []map[string]string) (*http.Request, error) {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)

	// Adicionar campos no formato [0][field], [1][field], etc.
	for i, item := range items {
		for key, value := range item {
			fieldName := fmt.Sprintf("[%d][%s]", i, key)
			if err := writer.WriteField(fieldName, value); err != nil {
				return nil, err
			}
		}
	}

	// Adicionar arquivos no formato [0][file], [1][file], etc.
	for i, fileMap := range files {
		for key, filePath := range fileMap {
			file, err := os.Open(filePath)
			if err != nil {
				return nil, fmt.Errorf("erro ao abrir arquivo %s: %w", filePath, err)
			}

			fieldName := fmt.Sprintf("[%d][%s]", i, key)
			part, err := writer.CreateFormFile(fieldName, filepath.Base(filePath))
			if err != nil {
				file.Close()
				return nil, err
			}

			if _, err := io.Copy(part, file); err != nil {
				file.Close()
				return nil, err
			}
			file.Close()
		}
	}

	if err := writer.Close(); err != nil {
		return nil, err
	}

	req, err := http.NewRequest(method, url, &body)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", writer.FormDataContentType())
	return req, nil
}

// AssertJSONResponse verifica se a resposta HTTP é JSON válido e contém campos esperados
func AssertJSONResponse(t TestingT, resp *httptest.ResponseRecorder, expectedStatus int, expectedFields map[string]interface{}) {
	if resp.Code != expectedStatus {
		t.Errorf("Status esperado %d, obtido %d", expectedStatus, resp.Code)
	}

	var data map[string]interface{}
	if err := json.Unmarshal(resp.Body.Bytes(), &data); err != nil {
		t.Errorf("Resposta não é JSON válido: %v", err)
		return
	}

	for key, expectedValue := range expectedFields {
		if actualValue, exists := data[key]; !exists {
			t.Errorf("Campo '%s' não encontrado na resposta", key)
		} else if actualValue != expectedValue {
			t.Errorf("Campo '%s': esperado %v, obtido %v", key, expectedValue, actualValue)
		}
	}
}

// TestingT é uma interface mínima para compatibilidade com testing.T e outros
type TestingT interface {
	Errorf(format string, args ...interface{})
	Fatalf(format string, args ...interface{})
}

// LoadTestConfig carrega uma configuração de teste com valores padrão
func LoadTestConfig() *config.Config {
	// CreateTestConfig já inclui transformações e entidades
	return CreateTestConfig()
}

// CreateTempDir cria um diretório temporário para testes
func CreateTempDir(prefix string) (string, func(), error) {
	dir, err := os.MkdirTemp("", prefix)
	if err != nil {
		return "", nil, err
	}

	cleanup := func() {
		os.RemoveAll(dir)
	}

	return dir, cleanup, nil
}

// ReadJSONFile lê um arquivo JSON e deserializa para uma estrutura
func ReadJSONFile(filePath string, v interface{}) error {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return err
	}

	return json.Unmarshal(data, v)
}

// WriteJSONFile escreve uma estrutura como JSON em um arquivo
func WriteJSONFile(filePath string, v interface{}) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(filePath, data, 0644)
}

// NormalizeJSON normaliza uma string JSON removendo espaços e quebras de linha
func NormalizeJSON(jsonStr string) string {
	var data interface{}
	if err := json.Unmarshal([]byte(jsonStr), &data); err != nil {
		return jsonStr
	}

	normalized, err := json.Marshal(data)
	if err != nil {
		return jsonStr
	}

	return string(normalized)
}

// ExtractJSONField extrai um campo específico de uma resposta JSON
func ExtractJSONField(t TestingT, resp *httptest.ResponseRecorder, fieldPath string) interface{} {
	var data map[string]interface{}
	if err := json.Unmarshal(resp.Body.Bytes(), &data); err != nil {
		t.Errorf("Resposta não é JSON válido: %v", err)
		return nil
	}

	parts := strings.Split(fieldPath, ".")
	current := data

	for i, part := range parts {
		if i == len(parts)-1 {
			return current[part]
		}

		if next, ok := current[part].(map[string]interface{}); ok {
			current = next
		} else {
			t.Errorf("Campo '%s' não é um objeto", part)
			return nil
		}
	}

	return nil
}
