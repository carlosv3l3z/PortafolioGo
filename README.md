# Portfolio API

Backend REST API built with Go, Fiber, PostgreSQL, and JWT authentication.

## Requirements

- Go 1.21+
- PostgreSQL 16+
- Docker & Docker Compose (optional)

## Quick Start

### With Docker Compose

```bash
cp .env.example .env
docker-compose up -d
```

The API will be available at `http://localhost:3000` and Swagger docs at `http://localhost:3000/swagger/`.

### Manual Setup

1. Install dependencies:

```bash
go mod download
```

2. Configure environment variables:

```bash
cp .env.example .env
# Edit .env with your database credentials
```

3. Run the server:

```bash
go run cmd/api/main.go
```

## API Documentation

Interactive Swagger documentation is available at `/swagger/` when the server is running.

## Project Structure

```
cmd/api/          - Application entry point
internal/
  config/         - Environment configuration
  database/       - Database connection and migrations
  dto/            - Data Transfer Objects (request/response)
  handlers/       - HTTP request handlers
  middleware/     - Authentication, CORS middleware
  models/         - Database models (GORM)
  repositories/   - Data access layer
  router/         - Route definitions
  services/       - Business logic layer
  utils/          - JWT, password hashing, response helpers
uploads/          - Uploaded project images
docs/             - Generated Swagger documentation
```
