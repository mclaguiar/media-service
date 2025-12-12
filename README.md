# Media Service

A Go-based media service for handling file uploads, downloads, and storage management using AWS S3 (or compatibles others object storages).

## Project Structure

```
media-service/
├── cmd/
│   └── api/
│       └── main.go
├── internal/
│   ├── config/
│   │   └── config.go
│   ├── http/
│   │   ├── handlers/
│   │   │   ├── upload.go
│   │   │   ├── download.go
│   │   │   ├── reports.go
│   │   │   └── health.go
│   │   ├── middleware/
│   │   │   ├── jwt.go
│   │   │   ├── logger.go
│   │   │   └── recovery.go
│   │   └── router.go
│   ├── services/
│   │   └── storage.go
│   ├── storage/
│   │   └── s3.go
│   └── domain/
│       └── models.go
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
- `ALLOWED_ENTITIES` - Comma-separated list of allowed entities (default: `product`)
- `TRANSFORMATIONS_CONFIG_PATH` - Path to JSON file with image transformation configurations (optional)
- `TRANSFORMATIONS_CONFIG` - JSON string with transformation configurations (optional, alternative to file)
- `LOG_LEVEL` - Logging level (default: `info`)

3. Run the service:
```bash
go run cmd/api/main.go
```

## API Endpoints

- `GET /health` - Health check endpoint
- `POST /api/v1/media/{entity}/{entityId}` - Upload media files (requires JWT auth)
- `PUT /api/v1/media/{entity}/{entityId}` - Update media metadata (requires JWT auth)
- `DELETE /api/v1/media/{entity}` - Delete media files (requires JWT auth)
- `GET /api/v1/download/{key}` - Download a file (requires JWT auth)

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

## Development

This is a base structure. The following features need to be implemented:

- [x] Complete S3-compatible upload/download implementation
- [ ] JWT token validation
- [ ] File upload handling
- [ ] Storage statistics
- [ ] Error handling and validation
- [ ] Unit tests
