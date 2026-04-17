# shrty - Secure URL Shortener

[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

A self-hosted URL shortener service for organizations to create branded short links.

## Features

- **Cryptographically secure short codes** - 8-character codes using `crypto/rand` (~48 bits entropy)
- **Protocol allowlist** - Only `http://` and `https://` URLs allowed
- **Private IP blocking** - Prevents SSRF attacks by blocking internal IP ranges
- **API key authentication** - Secure API access with configurable keys
- **Rate limiting** - Configurable per-IP rate limiting
- **Click tracking** - Built-in click count statistics
- **SQLite storage** - Simple, reliable persistence with zero external dependencies

## Quick Start

### Prerequisites

- Docker and Docker Compose
- Go 1.21+ (for local development)

### Configuration

1. Copy and edit the configuration:

```bash
cp config.yaml config.local.yaml
```

2. Update `config.local.yaml` with your settings:

```yaml
service:
  name: "shrty"
  domain: "yourdomain.com"
  base_url: "https://yourdomain.com"

database:
  path: "/app/data/urls.db"

auth:
  api_keys:
    - "your-secure-api-key-here"

security:
  rate_limit_per_min: 60
  max_url_length: 2048
  allowed_protocols:
    - "http"
    - "https"
  reserved_paths:
    - "up"
    - "api"
    - "health"
    - "admin"
```

### Running with Docker

```bash
docker compose up -d
```

### Running Locally

```bash
go mod download
go run ./cmd/server -config config.yaml
```

## API Endpoints

### Health Check

```
GET /up
```

Returns `200 OK` for health checks and CI pipelines.

### Create Short URL

```
POST /api/v1/urls
Authorization: Bearer <api_key>
Content-Type: application/json

{
  "long_url": "https://example.com/very/long/path",
  "short_code": "custom1"  // optional, auto-generated if omitted
}
```

### List URLs

```
GET /api/v1/urls?page=1&page_size=20
Authorization: Bearer <api_key>
```

### Get URL Details

```
GET /api/v1/urls/{short_code}
Authorization: Bearer <api_key>
```

### Update URL

```
PUT /api/v1/urls/{short_code}
Authorization: Bearer <api_key>
Content-Type: application/json

{
  "long_url": "https://example.com/new/path"
}
```

### Delete URL

```
DELETE /api/v1/urls/{short_code}
Authorization: Bearer <api_key>
```

### Get Stats

```
GET /api/v1/urls/{short_code}/stats
Authorization: Bearer <api_key>
```

### Redirect

```
GET /{short_code}
```

Redirects to the original long URL.

## Security Features

| Feature | Description |
|---------|-------------|
| Protocol allowlist | Only `http://` and `https://` allowed |
| Private IP blocking | Blocks `127.0.0.0/8`, `10.0.0.0/8`, `172.16.0.0/12`, `192.168.0.0/16`, `169.254.0.0/16`, `localhost` |
| Short code entropy | 8-char base62 = ~48 bits of entropy |
| Max URL length | Configurable (default 2048 chars) |
| Reserved paths | System paths blocked from use as short codes |
| Rate limiting | Per-IP limiting (default 60 req/min) |
| API key masking | Full keys never logged (only `****xxxx`) |

## Project Structure

```
shrty/
├── cmd/server/main.go           # Entry point
├── internal/
│   ├── api/
│   │   ├── handler.go           # HTTP handlers
│   │   ├── middleware.go        # Auth, rate limiting
│   │   └── router.go            # Route definitions
│   ├── config/config.go         # Configuration
│   ├── model/url.go             # Data models
│   ├── repository/url_repo.go   # SQLite operations
│   ├── service/url_service.go   # Business logic
│   └── shortener/generator.go    # Code generation
├── migrations/001_init.sql      # Schema
├── config.yaml                  # Configuration
├── Dockerfile
├── docker-compose.yaml
├── go.mod
└── README.md
```

## License

MIT License - see [LICENSE](LICENSE) for details.
