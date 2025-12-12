# Guia de Testes - Media Service

Este documento descreve a estratégia de testes automatizados para o Media Service.

## Estrutura de Testes

```
internal/
├── config/
│   ├── transformations_test.go    # Testes de transformações
│   └── entities_test.go           # Testes de validação de entidades
├── services/
│   └── media_test.go              # Testes de serviços de mídia
├── utils/
│   ├── string_test.go             # Testes de utilitários de string
│   └── pointer_test.go            # Testes de utilitários de ponteiros
├── storage/
│   └── mock_storage.go            # Mock de storage para testes
└── testutil/
    ├── fixtures.go                # Fixtures e helpers de teste
    └── helpers.go                 # Funções auxiliares de teste
```

## Executando Testes

### Todos os testes
```bash
go test ./...
```

### Testes com cobertura
```bash
go test ./... -cover
```

### Testes com cobertura detalhada
```bash
go test ./... -coverprofile=coverage.out
go tool cover -html=coverage.out
```

### Testes específicos
```bash
go test ./internal/config/... -v
go test ./internal/services/... -v
go test ./internal/utils/... -v
```

### Testes com race detector
```bash
go test ./... -race
```

## Tipos de Testes

### 1. Testes Unitários

Testam componentes isolados usando mocks:

- **Config**: Validação de configurações (transformações, entidades, auth, tenant)
- **Services**: Lógica de negócio (upload, delete, metadata)
- **Utils**: Funções auxiliares (string, pointer, path)

### 2. Testes de Integração

Testam a integração entre componentes:

- **HTTP Handlers**: Endpoints da API com servidor de teste
- **Storage**: Integração com mock storage
- **Image Processing**: Processamento de imagens com diferentes configurações

### 3. Testes com Diferentes Configurações

Usando table-driven tests para testar múltiplas configurações:

```go
tests := []struct {
    name        string
    config      Config
    input       Input
    expectError bool
    validate    func(t *testing.T, result Result)
}{
    // Casos de teste...
}
```

## Mock Storage

O `MockStorage` simula o comportamento do S3 sem necessidade de conexão real:

```go
mockStorage := storage.NewMockStorage()

// Configurar comportamento
mockStorage.SetUploadError("key", errors.New("upload failed"))
mockStorage.SetListObjects("prefix/", []string{"file1", "file2"})

// Verificar resultados
data, exists := mockStorage.GetObject("key")
tags, exists := mockStorage.GetTags("key")
```

## Fixtures e Helpers

### Criar Imagens de Teste

```go
imgData, err := testutil.CreateTestImage(100, 100, "jpg")
```

### Criar Configurações de Teste

```go
cfg := testutil.LoadTestConfig()
transformations := testutil.CreateTestTransformationsConfig()
entities := testutil.CreateTestEntitiesConfig()
```

### Criar Requisições Multipart

```go
req, err := testutil.CreateMultipartRequest(
    "POST",
    "/api/v1/media/product/123",
    map[string]string{"type": "image", "order": "1"},
    map[string]string{"file": "/path/to/image.jpg"},
)
```

## Exemplos de Testes

### Teste de Transformação de Nome de Arquivo

```go
func TestBuildTransformedFilename(t *testing.T) {
    transformation := Transformation{
        Format: "webp",
        Naming: "{prefix}{filename}-{hash}.{format}",
    }
    resolution := Resolution{
        Width:  1920,
        Height: 1080,
        Name:   "large",
        Prefix: "1-",
    }
    
    result := transformation.BuildTransformedFilename(
        "imagem.jpg",
        resolution,
        "a1b2c3d4e5f6",
    )
    
    assert.Equal(t, "1-imagem-a1b2c3d4e5f6.webp", result)
}
```

### Teste de Upload de Mídia

```go
func TestMediaService_UploadMedia(t *testing.T) {
    mockStorage := storage.NewMockStorage()
    cfg := testutil.LoadTestConfig()
    service := NewMediaService(mockStorage, cfg)
    
    imgData, _ := testutil.CreateTestImage(100, 100, "jpg")
    input := UploadMediaInput{
        TenantID: "tenant-1",
        Entity:   "product",
        EntityID: "123",
        Items: []domain.MediaUploadItem{
            {
                File:     bytes.NewReader(imgData),
                Filename: "test.jpg",
                Type:     "image",
            },
        },
    }
    
    results, err := service.UploadMedia(context.Background(), input)
    require.NoError(t, err)
    assert.Len(t, results, 1)
}
```

## Cobertura de Testes

### Configurações Testadas

- ✅ Transformações (formato, resoluções, naming patterns)
- ✅ Entidades (validação de ID, atributos, maxImages)
- ✅ Autenticação (JWT, API Key, OAuth2)
- ✅ Multitenancy (header, JWT, subdomain, path)

### Serviços Testados

- ✅ Upload de mídia (com e sem transformações)
- ✅ Delete de mídia
- ✅ Get metadata
- ✅ Validação de entidades

### Utils Testados

- ✅ ToCamelCase
- ✅ SanitizeFilename
- ✅ TrimQuotes
- ✅ NormalizeString
- ✅ DerefInt, DerefString, DerefInt64

## Próximos Passos

- [ ] Testes de integração HTTP completos
- [ ] Testes de performance (benchmarks)
- [ ] Testes de concorrência (race conditions)
- [ ] Testes de hot-reload de configurações
- [ ] Testes de middleware (auth, tenant)
- [ ] Testes end-to-end com servidor real

## Boas Práticas

1. **Use table-driven tests** para múltiplos cenários
2. **Isole dependências** com mocks
3. **Teste casos de erro** além de casos de sucesso
4. **Valide resultados** com assertions claras
5. **Mantenha testes rápidos** (< 1 segundo por teste)
6. **Use helpers** para reduzir duplicação
7. **Documente casos complexos** com comentários

## CI/CD

Os testes devem ser executados automaticamente em:

- Pull Requests
- Commits para `main`
- Builds de release

Exemplo de workflow GitHub Actions:

```yaml
name: Tests
on: [push, pull_request]
jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v2
      - uses: actions/setup-go@v2
      - run: go test ./... -v -cover
```

