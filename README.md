# Production-Grade Golang Project

This project is a production-grade Golang web API built with Gin, GORM, Viper, and PostgreSQL.

## Features

- **Clean Architecture**: Separation of concerns (Domain, Adapters, Infrastructure).
- **Configuration**: Viper support for environment variables and config files.
- **Logging**: Zap logger with logfmt (console) and JSON (file) support.
- **Database**: GORM with PostgreSQL 18.
- **Docker**: Multi-stage Dockerfile and docker-compose for local development.
- **API Response**: Standardized JSON response format.

## Prerequisites

- Go 1.23+
- Docker & Docker Compose

## Getting Started

### Local Development

1. **Clone the repository**
   ```bash
   git clone <repo-url>
   cd gin-project
   ```

2. **Run with Docker Compose**
   ```bash
   docker-compose up --build
   ```
   The API will be available at `http://localhost:8080`.

3. **Run Locally (without Docker)**
   Ensure you have a running PostgreSQL instance and update `config.yaml` accordingly.
   ```bash
   go run cmd/api/main.go
   ```

## API Endpoints

- `GET /health`: Health check

## Project Structure

```
.
├── cmd/
│   └── api/            # Entry point
├── internal/
│   ├── adapters/       # HTTP Handlers, Repositories
│   ├── core/           # Domain Entities, Ports (Business Logic)
│   └── infrastructure/ # DB, Logger, Server, Config
├── pkg/                # Shared packages (Response, Utils)
├── config.yaml         # Default configuration
├── Dockerfile          # Multi-stage build
└── docker-compose.yml  # Local dev setup
```
