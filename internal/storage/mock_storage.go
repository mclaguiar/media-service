package storage

import (
	"io"
	"sync"
)

// MockStorage é uma implementação mock da interface Storage para testes
type MockStorage struct {
	mu           sync.RWMutex
	objects      map[string][]byte
	metadata     map[string]map[string]string
	tags         map[string]map[string]string
	uploadErrors map[string]error // Para simular erros de upload
	deleteErrors map[string]error // Para simular erros de delete
	listPrefixes map[string][]string
}

// NewMockStorage cria uma nova instância de MockStorage
func NewMockStorage() *MockStorage {
	return &MockStorage{
		objects:      make(map[string][]byte),
		metadata:     make(map[string]map[string]string),
		tags:         make(map[string]map[string]string),
		uploadErrors: make(map[string]error),
		deleteErrors: make(map[string]error),
		listPrefixes: make(map[string][]string),
	}
}

// Upload simula o upload de um arquivo
func (m *MockStorage) Upload(reader io.Reader, filename string, opts *UploadOptions) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Verificar se há erro simulado para este arquivo
	if err, exists := m.uploadErrors[filename]; exists {
		return "", err
	}

	data, err := io.ReadAll(reader)
	if err != nil {
		return "", err
	}

	m.objects[filename] = data

	if opts != nil {
		if opts.Metadata != nil {
			m.metadata[filename] = make(map[string]string)
			for k, v := range opts.Metadata {
				m.metadata[filename][k] = v
			}
		}
		if opts.Tags != nil {
			m.tags[filename] = make(map[string]string)
			for k, v := range opts.Tags {
				m.tags[filename][k] = v
			}
		}
	}

	return filename, nil
}

// Download simula o download de um arquivo
func (m *MockStorage) Download(key string) ([]byte, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	data, exists := m.objects[key]
	if !exists {
		return nil, ErrObjectNotFound
	}

	return data, nil
}

// Delete simula a exclusão de um arquivo
func (m *MockStorage) Delete(key string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Verificar se há erro simulado
	if err, exists := m.deleteErrors[key]; exists {
		return err
	}

	delete(m.objects, key)
	delete(m.metadata, key)
	delete(m.tags, key)

	return nil
}

// DeletePrefix simula a exclusão de todos os arquivos com um prefixo
func (m *MockStorage) DeletePrefix(prefix string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	var keysToDelete []string
	for key := range m.objects {
		if len(key) >= len(prefix) && key[:len(prefix)] == prefix {
			keysToDelete = append(keysToDelete, key)
		}
	}

	for _, key := range keysToDelete {
		delete(m.objects, key)
		delete(m.metadata, key)
		delete(m.tags, key)
	}

	return nil
}

// ListObjects simula a listagem de objetos com um prefixo
func (m *MockStorage) ListObjects(prefix string) ([]string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	// Se há uma lista pré-configurada para este prefixo, retorná-la
	if list, exists := m.listPrefixes[prefix]; exists {
		return list, nil
	}

	var keys []string
	for key := range m.objects {
		if len(key) >= len(prefix) && key[:len(prefix)] == prefix {
			keys = append(keys, key)
		}
	}

	return keys, nil
}

// SetUploadError configura um erro simulado para um upload específico
func (m *MockStorage) SetUploadError(filename string, err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.uploadErrors[filename] = err
}

// SetDeleteError configura um erro simulado para um delete específico
func (m *MockStorage) SetDeleteError(key string, err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.deleteErrors[key] = err
}

// SetListObjects configura uma lista pré-definida de objetos para um prefixo
func (m *MockStorage) SetListObjects(prefix string, keys []string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.listPrefixes[prefix] = keys
}

// GetObject retorna o conteúdo de um objeto (para verificação em testes)
func (m *MockStorage) GetObject(key string) ([]byte, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	data, exists := m.objects[key]
	return data, exists
}

// GetMetadata retorna os metadados de um objeto (para verificação em testes)
func (m *MockStorage) GetMetadata(key string) (map[string]string, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	meta, exists := m.metadata[key]
	return meta, exists
}

// GetTags retorna as tags de um objeto (para verificação em testes)
func (m *MockStorage) GetTags(key string) (map[string]string, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	tags, exists := m.tags[key]
	return tags, exists
}

// Clear limpa todos os objetos armazenados (útil para testes)
func (m *MockStorage) Clear() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.objects = make(map[string][]byte)
	m.metadata = make(map[string]map[string]string)
	m.tags = make(map[string]map[string]string)
	m.uploadErrors = make(map[string]error)
	m.deleteErrors = make(map[string]error)
	m.listPrefixes = make(map[string][]string)
}

// ObjectCount retorna o número de objetos armazenados
func (m *MockStorage) ObjectCount() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.objects)
}

var ErrObjectNotFound = &StorageError{Message: "objeto não encontrado"}

type StorageError struct {
	Message string
}

func (e *StorageError) Error() string {
	return e.Message
}
