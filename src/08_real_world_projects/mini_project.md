# Projects Overview

See individual project files below. Each is a complete build guide.

## Project 1: CLI Todo App

### Architecture
```
todo/
├── main.go
├── todo/
│   ├── task.go      ← Task type + operations
│   └── store.go     ← JSON file persistence
└── cmd/
    ├── add.go
    ├── list.go
    ├── done.go
    └── delete.go
```

### Commands
```bash
todo add "Buy groceries"
todo list
todo list --done
todo done 1
todo delete 1
```

### Data Model
```go
type Task struct {
    ID        int       `json:"id"`
    Title     string    `json:"title"`
    Done      bool      `json:"done"`
    CreatedAt time.Time `json:"created_at"`
}
```

### Key Implementation Notes
- Save to `~/.todo.json`
- Atomic writes (write temp file, rename)
- Flag parsing with `flag` package

---

## Project 2: URL Shortener API

### Architecture
```
shortener/
├── main.go
├── handler/
│   ├── shorten.go   ← POST /shorten
│   └── redirect.go  ← GET /{code}
├── store/
│   └── memory.go    ← in-memory map
└── util/
    └── code.go      ← random code generator
```

### Endpoints
```
POST /shorten         → { "url": "https://..." } → { "code": "abc123", "short": "http://localhost/abc123" }
GET  /{code}          → 301 redirect to original URL
GET  /stats/{code}    → { "url": "...", "visits": 42 }
```

### Key Notes
- 6-char base62 random code
- Check for collision on generate
- Thread-safe map with RWMutex

---

## Project 3: File Upload Service

### Architecture
```
uploader/
├── main.go
├── handler/
│   └── upload.go
├── storage/
│   └── disk.go
└── config/
    └── config.go
```

### Endpoints
```
POST /upload          → multipart form, returns file ID
GET  /files/{id}      → download file
DELETE /files/{id}    → remove file
```

### Key Notes
- Max file size: 10MB (limit with `http.MaxBytesReader`)
- Save with UUID filename to avoid conflicts
- Content-Type detection with `http.DetectContentType`
- Stream to disk (don't buffer entire file in memory)

---

## Project 4: Real-time Chat Server

### Architecture
```
chat/
├── main.go
├── hub/
│   └── hub.go       ← connection registry, broadcast
├── client/
│   └── client.go    ← per-connection goroutines
└── handler/
    └── ws.go        ← WebSocket upgrade
```

### Message Flow
```
Client → [readPump goroutine] → Hub.broadcast channel → [writePump goroutines] → All Clients
```

### Hub Design
```go
type Hub struct {
    clients    map[*Client]bool
    broadcast  chan []byte
    register   chan *Client
    unregister chan *Client
}

func (h *Hub) Run() {
    for {
        select {
        case c := <-h.register:   h.clients[c] = true
        case c := <-h.unregister: delete(h.clients, c); close(c.send)
        case msg := <-h.broadcast:
            for c := range h.clients { c.send <- msg }
        }
    }
}
```

### Key Notes
- Use `gorilla/websocket` or `nhooyr.io/websocket`
- Ping/pong for connection keepalive
- Max message size limit
- Write deadline to detect dead connections

---

## Project 5: Mini Microservice System

### Services
```
api-gateway   :8080  → routes to services
user-service  :8081  → CRUD users
post-service  :8082  → CRUD posts
```

### Architecture
```
microservices/
├── gateway/
│   └── main.go     ← reverse proxy + routing
├── user-svc/
│   └── main.go     ← user service
├── post-svc/
│   └── main.go     ← post service
└── shared/
    └── models.go   ← shared types
```

### Key Notes
- Gateway uses `httputil.ReverseProxy`
- Services communicate via HTTP
- Each service has its own data store
- Context propagation with X-Request-ID header
