# Media Service

A Go-based media service for handling file uploads, image transformations, and storage management using AWS S3 (or compatible object storages like MinIO, DigitalOcean Spaces).

## Features

- 🖼️ **Image Processing**: Automatic image transformations (resize, format conversion)
- 🔄 **Cache Busting**: Content-based hash for CDN cache invalidation
- 🏢 **Multitenancy**: Support for multiple tenants with flexible identification
- 🔐 **Authentication**: Configurable authentication methods (JWT, API Key, OAuth2)
- ⚙️ **Dynamic Configuration**: Hot-reloadable configurations for transformations and entities
- ✅ **Comprehensive Testing**: Unit and integration tests with high coverage
- 📊 **Metadata Management**: Automatic metadata generation and storage
- 🚀 **Production Ready**: Graceful shutdown, structured logging, error handling

## Project Structure

```
media-service/
├── cmd/
│   └── api/
│       └── main.go
├── internal/
│   ├── config/
│   │   ├── config.go
│   │   ├── transformations.go
│   │   ├── entities.go
│   │   ├── auth.go
│   │   ├── watcher.go
│   │   └── *_test.go
│   ├── http/
│   │   ├── handlers/
│   │   │   ├── media.go
│   │   │   ├── health.go
│   │   │   └── status.go
│   │   ├── middleware/
│   │   │   ├── auth.go
│   │   │   ├── logger.go
│   │   │   └── recovery.go
│   │   └── router.go
│   ├── services/
│   │   ├── media.go
│   │   ├── image_processor.go
│   │   ├── parser.go
│   │   └── *_test.go
│   ├── storage/
│   │   ├── s3.go
│   │   └── mock_storage.go
│   ├── domain/
│   │   ├── models.go
│   │   └── media.go
│   ├── utils/
│   │   ├── string.go
│   │   ├── pointer.go
│   │   ├── path.go
│   │   └── *_test.go
│   └── testutil/
│       ├── fixtures.go
│       └── helpers.go
├── transformations.json
├── entities.json
├── auth.json
├── tenant.json
├── TESTING.md
└── README.md
```

## Setup

1. Install dependencies:
```bash
go mod download
```

2. Set environment variables (use `env.example` as a base):
```bash
cp env.example .env
source .env
```

**Environment Variables:**
- `SERVER_ADDRESS` - Server address (default: `:8080`)
- `JWT_SECRET` - Secret key for JWT validation
- `AWS_REGION` - AWS region (default: `us-east-1`)
- `AWS_BUCKET` - S3-compatible bucket name (required)
- `AWS_ENDPOINT` - Custom endpoint URL for S3-compatible storage (optional, leave empty for AWS S3)
  - Examples: `http://localhost:9000` (MinIO), `https://nyc3.digitaloceanspaces.com` (DigitalOcean Spaces)
- `AWS_TLS_INSECURE` - Skip TLS certificate verification (default: `false`)
  - Set to `true`, `1`, or `yes` to ignore SSL certificate validation (useful for self-signed certificates in development)
  - **Warning:** Only use in development/testing environments, never in production
- `AWS_ACCESS_KEY_ID` - Access key for S3-compatible storage
- `AWS_SECRET_ACCESS_KEY` - Secret key for S3-compatible storage
- `ALLOWED_ENTITIES` - Comma-separated list of allowed entities (default: `product`) - **Deprecated**: Use `ENTITIES_CONFIG_PATH` or `ENTITIES_CONFIG`
- `TRANSFORMATIONS_CONFIG_PATH` - Path to JSON file with image transformation configurations (optional)
- `TRANSFORMATIONS_CONFIG` - JSON string with transformation configurations (optional, alternative to file)
- `ENTITIES_CONFIG_PATH` - Path to JSON file with entity validation configurations (optional)
- `ENTITIES_CONFIG` - JSON string with entity validation configurations (optional, alternative to file)
- `AUTH_CONFIG_PATH` - Path to JSON file with authentication configurations (optional)
- `AUTH_CONFIG` - JSON string with authentication configurations (optional, alternative to file)
- `TENANT_CONFIG_PATH` - Path to JSON file with multitenancy configurations (optional)
- `TENANT_CONFIG` - JSON string with multitenancy configurations (optional, alternative to file)
- `CONFIG_RELOAD_INTERVAL` - Interval for hot-reloading configuration files (default: `2s`)
- `LOG_LEVEL` - Logging level (default: `info`)

3. Run the service:
```bash
go run cmd/api/main.go
```

## API Endpoints

- `GET /health` - Health check endpoint (no auth required)
- `GET /status` - Application status and loaded configurations (no auth required)
- `GET /api/v1/media/{entity}/{entityId}` - Get media metadata (requires auth)
- `POST /api/v1/media/{entity}/{entityId}` - Upload media files (replaces all images, requires auth)
- `PUT /api/v1/media/{entity}/{entityId}` - Upsert media files (adds or replaces specific images, requires auth)
- `PATCH /api/v1/media/{entity}/{entityId}` - Same as PUT (requires auth)
- `DELETE /api/v1/media/{entity}/{entityId}` - Delete all media files for an entity (requires auth)

## Image Transformations Configuration

The service supports configurable image transformations per entity. Transformations are defined via JSON configuration.

### Configuration Methods

**Option 1: JSON File**
```bash
TRANSFORMATIONS_CONFIG_PATH=./transformations.json
```

**Option 2: Environment Variable**
```bash
TRANSFORMATIONS_CONFIG='{"entities":{"product":{"transformations":[...]}}}'
```

### Configuration Structure

```json
{
  "entities": {
    "product": {
      "transformations": [
        {
          "format": "webp",
          "resolutions": [
            {
              "width": 1920,
              "height": 1080,
              "name": "large",
              "prefix": "1-",
              "quality": 85
            }
          ],
          "naming": "{prefix}{filename}.{format}"
        }
      ]
    }
  }
}
```

### Naming Pattern Variables

The `naming` field supports the following variables:
- `{filename}` - Original filename without extension
- `{format}` - Output format (webp, jpg, png, etc.)
- `{resolution}` - Resolution name
- `{width}` - Image width
- `{height}` - Image height
- `{prefix}` - Resolution prefix (if defined)
- `{suffix}` - Resolution suffix (if defined)
- `{hash}` or `{cachebust}` - MD5 hash of file content (12 characters) for cache busting in CDN

**Cache Busting:** When a file is updated, the hash changes automatically, forcing CDN to fetch the new version. This ensures proper cache invalidation without manual configuration.

### Examples

**Product with prefix:**
- Original: `imagem.jpg`
- Pattern: `{prefix}{filename}.{format}`
- Result: `1-imagem.webp`, `2-imagem.webp`, `3-imagem.webp`

**SKU with suffix:**
- Original: `foto.jpg`
- Pattern: `{filename}{suffix}.{format}`
- Result: `foto-square.webp`, `foto-thumb.webp`

**Banner with custom prefix:**
- Original: `banner.jpg`
- Pattern: `{prefix}{filename}.{format}`
- Result: `desktop-banner.webp`, `tablet-banner.webp`, `mobile-banner.webp`

See `transformations.example.json` for complete examples.

## Testing

The project includes comprehensive automated tests covering:

- **Unit Tests**: Config, services, utils
- **Integration Tests**: HTTP handlers, storage operations
- **Mock Storage**: In-memory storage implementation for testing
- **Test Utilities**: Helpers for creating test fixtures and assertions

### Running Tests

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test ./... -cover

# Run tests with detailed output
go test ./... -v

# Run tests for a specific package
go test ./internal/config/... -v
go test ./internal/services/... -v
go test ./internal/utils/... -v

# Generate coverage report
go test ./... -coverprofile=coverage.out
go tool cover -html=coverage.out
```

For detailed testing documentation, see [TESTING.md](TESTING.md).

## Features

### Implemented

- [x] Complete S3-compatible upload/download implementation
- [x] Image transformations (resize, format conversion)
- [x] Configurable transformations per entity
- [x] Dynamic entity validation (required/allowed attributes, regex patterns, max images)
- [x] Cache busting with content hash
- [x] Metadata generation and storage
- [x] Hot-reload of configuration files
- [x] Multitenancy support (header, JWT, subdomain, path)
- [x] Authentication configuration (JWT, API Key, OAuth2)
- [x] Comprehensive error handling and validation
- [x] Unit tests with high coverage
- [x] HTTP request/response logging with colors
- [x] Graceful shutdown

### Configuration Features

- **Dynamic Transformations**: Configure image transformations per entity via JSON
- **Dynamic Entity Validation**: Define validation rules (required attributes, allowed attributes, ID patterns, max images)
- **Hot-Reload**: Configuration files are automatically reloaded when changed (no restart needed)
- **Multitenancy**: Support for multiple tenants with configurable identification methods
- **Authentication**: Configurable authentication methods (JWT, API Key, OAuth2)

### Pending Implementation

- [ ] Real JWT token validation (currently mocked)
- [ ] Real API Key validation (currently mocked)
- [ ] OAuth2 implementation
- [ ] Subdomain-based tenant extraction
- [ ] Path-based tenant extraction
- [ ] Performance benchmarks
- [ ] End-to-end integration tests
