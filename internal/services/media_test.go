package services

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"media-service/internal/domain"
	"media-service/internal/storage"
	"media-service/internal/testutil"
)

func TestMediaService_ValidateEntity(t *testing.T) {
	mockStorage := storage.NewMockStorage()
	cfg := testutil.LoadTestConfig()
	service := NewMediaService(mockStorage, cfg)

	tests := []struct {
		name        string
		entity      string
		entityID    string
		expectError bool
	}{
		{
			name:        "entidade válida com ID numérico",
			entity:      "product",
			entityID:    "123",
			expectError: false,
		},
		{
			name:        "entidade válida com ID alfanumérico",
			entity:      "sku",
			entityID:    "SKU-123-ABC",
			expectError: false,
		},
		{
			name:        "entidade inválida",
			entity:      "invalid",
			entityID:    "123",
			expectError: true,
		},
		{
			name:        "ID inválido para entidade",
			entity:      "product",
			entityID:    "abc",
			expectError: true, // product espera apenas números (^\d+$)
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, _, err := service.ValidateEntity(tt.entity, tt.entityID)
			if tt.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

// Nota: Testes de upload completo requerem multipart.FileHeader que é complexo de mockar
// Estes testes focam em validação e lógica de negócio
// Para testes de integração completos, usar httptest com requisições HTTP reais

func TestMediaService_DeleteMedia(t *testing.T) {
	mockStorage := storage.NewMockStorage()
	cfg := testutil.LoadTestConfig()
	service := NewMediaService(mockStorage, cfg)

	// Simular arquivos existentes - criar objetos primeiro
	prefix := "tenant-1/product/123/"
	objects := []string{
		prefix + "original/image.jpg",
		prefix + "1-image-abc123.webp",
		prefix + "metadata-image.json",
	}

	// Criar os objetos no mock
	for _, key := range objects {
		_, err := mockStorage.Upload(bytes.NewReader([]byte("test")), key, nil)
		require.NoError(t, err)
	}

	// Verificar que os objetos foram criados
	keysBefore, _ := mockStorage.ListObjects(prefix)
	assert.Len(t, keysBefore, 3, "deve ter 3 objetos antes da exclusão")

	err := service.DeleteMedia(context.Background(), "tenant-1", "product", "123")
	assert.NoError(t, err)

	// Verificar se os objetos foram deletados
	keysAfter, _ := mockStorage.ListObjects(prefix)
	assert.Empty(t, keysAfter, "todos os objetos devem ter sido deletados")
}

func TestMediaService_GetMediaMetadata(t *testing.T) {
	mockStorage := storage.NewMockStorage()
	cfg := testutil.LoadTestConfig()
	service := NewMediaService(mockStorage, cfg)

	// Criar metadata de teste
	metadata := domain.MediaMetadata{
		TenantID: "tenant-1",
		Entity:   "product",
		EntityID: "123",
		Tags:     map[string]string{"order": "1"},
		Files: []domain.FileMetadata{
			{
				URL:      "tenant-1/product/123/original/image.jpg",
				Width:    100,
				Height:   100,
				Format:   "jpg",
				Size:     1024,
				Filename: "image.jpg",
			},
		},
	}

	metadataJSON, err := json.Marshal(metadata)
	require.NoError(t, err)

	// Simular arquivo metadata existente
	metadataKey := "tenant-1/product/123/metadata-image.json"
	mockStorage.Upload(bytes.NewReader(metadataJSON), metadataKey, nil)

	// Simular listagem de objetos
	prefix := "tenant-1/product/123/"
	mockStorage.SetListObjects(prefix, []string{metadataKey})

	results, err := service.GetMediaMetadata(context.Background(), "tenant-1", "product", "123")
	require.NoError(t, err)
	require.Len(t, results, 1)

	result := results[0]
	assert.Equal(t, "tenant-1", result.TenantID)
	assert.Equal(t, "product", result.Entity)
	assert.Equal(t, "123", result.EntityID)
}
