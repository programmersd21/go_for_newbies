# Capstone: Deployment Guide

## Build

```bash
# Build binary
go build -o taskflow ./cmd/server

# Cross-compile for Linux
GOOS=linux GOARCH=amd64 go build -o taskflow-linux ./cmd/server
```

## Docker

```dockerfile
FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o taskflow ./cmd/server

FROM scratch
COPY --from=builder /app/taskflow /taskflow
EXPOSE 8080
CMD ["/taskflow"]
```

## Environment Variables

```bash
PORT=8080
JWT_SECRET=your-production-secret-min-32-chars
LOG_LEVEL=info
```

## Test All Endpoints

```bash
# Register
curl -X POST localhost:8080/auth/register \
  -H 'Content-Type: application/json' \
  -d '{"name":"Alice","email":"alice@example.com","password":"secret"}'

# Login
curl -X POST localhost:8080/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"email":"alice@example.com","password":"secret"}'

# Use token
TOKEN="..."
curl localhost:8080/projects -H "Authorization: Bearer $TOKEN"

# Create project
curl -X POST localhost:8080/projects \
  -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{"name":"My Project"}'
```

## Scaling Considerations

1. Replace in-memory stores with Postgres (use `database/sql` + `pgx` driver)
2. Add Redis for JWT blacklist (logout)
3. Add connection pooling: `db.SetMaxOpenConns(25)`
4. Run multiple instances behind a load balancer (stateless JWT)
5. Add distributed tracing (OpenTelemetry)
