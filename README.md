# URL Shortener

A production-ready URL shortener service built with Go, PostgreSQL, and Docker.

## Features

- Shorten long URLs
- Redirect short URLs to original URLs
- Duplicate URL detection (returns existing short code)
- RESTful API
- Simple web UI
- Persistent PostgreSQL storage
- Docker support
- CI/CD with GitHub Actions

## Project Structure

```
.
├── cmd/
│   └── server/           # Application entry point
├── internal/
│   ├── handler/          # HTTP handlers
│   ├── service/          # Business logic
│   ├── repository/       # Database operations
│   └── model/           # Data models
├── migrations/           # Database migrations
├── ui/                   # Static HTML UI
├── .github/workflows/    # CI/CD workflows
├── Dockerfile
├── docker-compose.yml
├── Makefile
└── go.mod
```

## Environment Variables

| Variable        | Description                      | Default                          |
|----------------|----------------------------------|----------------------------------|
| `DATABASE_URL` | PostgreSQL connection string     | `postgres://postgres:postgres@localhost:5432/urlshortener` |
| `BASE_URL`     | Base URL for shortened URLs      | `http://localhost:8080`          |
| `PORT`         | Server port                      | `8080`                           |
| `POSTGRES_USER`| PostgreSQL username (Docker)     | `postgres`                       |
| `POSTGRES_PASSWORD`| PostgreSQL password (Docker) | `postgres`                       |
| `POSTGRES_DB`  | PostgreSQL database name (Docker) | `urlshortener`                   |

## Local Development

### Prerequisites

- Go 1.21+
- PostgreSQL 16+
- Docker (optional)

### Setup

1. Clone the repository:
```bash
git clone <repo-url>
cd url_shortener-deployed
```

2. Install dependencies:
```bash
go mod download
```

3. Set up PostgreSQL:
```bash
psql -U postgres -c "CREATE DATABASE urlshortener;"
psql -U postgres -d urlshortener -f migrations/001_init.up.sql
```

4. Run the application:
```bash
make run
```

The server will start on `http://localhost:8080`.

## Makefile Commands

| Command         | Description                              |
|----------------|------------------------------------------|
| `make run`      | Run the application locally               |
| `make test`     | Run all tests                            |
| `make lint`     | Run golangci-lint                        |
| `make build`    | Build the Go binary                      |
| `make docker-build` | Build Docker image                |
| `make docker-up` | Start app + DB using Docker Compose |
| `make docker-down` | Stop Docker Compose                  |
| `make migrate`  | Run database migrations                  |
| `make ci`       | Run all CI checks (test + lint)         |
| `make help`     | Show all available commands             |

## Running with Docker

### Using Docker Compose (Recommended)

1. Copy `.env.example` to `.env` and configure:
```bash
cp .env.example .env
```

2. Start the services:
```bash
make docker-up
```

3. Run migrations (if needed):
```bash
docker-compose exec postgres psql -U postgres -d urlshortener -f /migrations/001_init.up.sql
```

4. Stop the services:
```bash
make docker-down
```

### Using Docker Build

```bash
make docker-build
docker run -p 8080:8080 -e DATABASE_URL="postgres://user:pass@host:5432/dbname" url_shortener:latest
```

## API Endpoints

### Create Short URL

**POST** `/shorten`

Request:
```json
{
  "original_url": "https://example.com"
}
```

Response:
```json
{
  "short_url": "http://localhost:8080/ABC123"
}
```

### Redirect to Original URL

**GET** `/{shortCode}`

Redirects to the original URL with 301 status.

## Testing

Run all tests:
```bash
make test
```

Run tests with coverage:
```bash
go test -v -race -cover ./...
```

## Linting

Run linter:
```bash
make lint
```

## CI/CD Pipeline

### CI (Continuous Integration)

Triggered on PRs and pushes to `main`:
- Runs tests (`make test`)
- Runs linter (`make lint`)

### CD (Continuous Deployment)

Triggered on push to `main`:
1. Builds Docker image
2. Tags image (`latest` + commit SHA)
3. Pushes image to Docker Hub
4. Deploys to VPS via SSH

### GitHub Secrets Required

For CI/CD to work, configure these secrets in your GitHub repository:

| Secret            | Description                          |
|-------------------|--------------------------------------|
| `REGISTRY_USERNAME`| Docker Hub username                 |
| `REGISTRY_PASSWORD`| Docker Hub password or access token |
| `VPS_HOST`        | VPS hostname or IP address           |
| `VPS_USER`        | SSH username for VPS                 |
| `VPS_SSH_KEY`     | Private SSH key for VPS access       |

### VPS Setup

On your VPS:

1. Install Docker and Docker Compose
2. Clone the repository:
```bash
git clone <repo-url> /opt/url_shortener
cd /opt/url_shortener
```
3. Copy `.env.example` to `.env` and configure
4. Ensure the user has Docker permissions

## Duplicate URL Strategy

The service detects duplicate URLs and returns the existing short code instead of creating a new one. This is implemented using a unique constraint on the `original_url` field in the database.

## License

MIT
