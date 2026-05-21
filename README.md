# Source Asia Backend Assignment

## Run

```bash
go mod tidy
go run cmd/server/main.go
```

Server runs on:
http://localhost:8080

## Endpoints

### POST /request

### GET /stats

### POST /products

### GET /products

### GET /products/{id}

### POST /products/{id}/media

## Design Decisions

- Rolling window rate limiting
- Per-user mutex for concurrency safety
- Separate media storage for lightweight list responses

## Production Limitations

- In-memory only
- Restart loses state
- Single instance service

## Improvements

- Redis for distributed rate limiting
- PostgreSQL
- CDN-backed media
