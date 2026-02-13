# GoBlog API

A RESTful blog API built with Go, following Clean Architecture (Hexagonal Architecture) principles.

## Tech Stack

- **Go 1.25**
- **Chi** - HTTP router
- **MySQL** - Database
- **golang-migrate** - Database migrations
- **ReDoc** - API documentation

## Project Structure

```
├── cmd/api/                   # Application entrypoint
├── internal/
│   ├── adapters/http/         # HTTP handlers, routes, DTOs
│   ├── application/usecases/  # Use case implementations
│   ├── domain/
│   │   ├── entities/          # Domain entities
│   │   ├── repositories/      # Repository interfaces
│   │   └── usecases/          # Use case interfaces
│   └── infrastructure/        # Database implementations
├── migrations/                # SQL migration files
└── docs/                      # OpenAPI specification
```

## Prerequisites

- Go 1.25+
- MySQL

## Environment Variables

| Variable | Description          |
|----------|----------------------|
| `DB_DSN` | MySQL connection DSN |

## Getting Started

### Using Docker (recommended)

```bash
docker compose up --build
```

This starts MySQL and the API. Migrations run automatically on startup.

### Running locally

```bash
go mod download
DB_DSN="user:password@tcp(localhost:3306)/goblog?parseTime=true" go run cmd/api/main.go
```

The server starts on port **8080**.

## API Endpoints

| Method   | Endpoint               | Description         |
|----------|------------------------|---------------------|
| `POST`   | `/api/v1/categories`   | Create a category   |
| `POST`   | `/api/v1/posts`        | Create a post       |
| `GET`    | `/api/v1/posts`        | List all posts      |
| `GET`    | `/api/v1/posts/{id}`   | Get a post by ID    |
| `PATCH`  | `/api/v1/posts/{id}`   | Update a post       |
| `DELETE` | `/api/v1/posts/{id}`   | Delete a post       |

## API Documentation

Interactive API docs are available at:

```
http://localhost:8080/docs
```

Powered by [ReDoc](https://github.com/Redocly/redoc) with an OpenAPI 3.0 specification.

## License

This project is open source.
