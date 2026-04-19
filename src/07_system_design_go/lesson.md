# Module 07: System Design in Go

## Scalable Backend Architecture

```
Client → Load Balancer → [API Servers] → [Database / Cache]
                              ↑
                         [Auth Service]
```

**Horizontal scaling**: run multiple instances of your Go service. Stateless by design.

## Stateless vs Stateful

**Stateless** (preferred for APIs):
- No session stored on server
- Auth via JWT (token carries state)
- Any instance handles any request
- Scales horizontally with no coordination

**Stateful**:
- WebSocket connections, stream processors
- Require sticky sessions or distributed state (Redis)

## Service Decomposition

Monolith first, decompose when needed:
```
Monolith → Service boundaries emerge → Extract services
```

Signs to extract a service:
- Different scaling requirements
- Different deployment cycles
- Different teams

**In Go**: use clear package boundaries before microservices. Internal packages (`internal/`) enforce this.

## Repository Pattern (DB abstraction)

```go
type UserRepository interface {
    Create(ctx context.Context, u *User) error
    GetByID(ctx context.Context, id int) (*User, error)
    GetByEmail(ctx context.Context, email string) (*User, error)
    List(ctx context.Context, limit, offset int) ([]*User, error)
}

// Postgres implementation
type pgUserRepo struct{ db *sql.DB }
// Mock implementation (for tests)
type mockUserRepo struct{ users map[int]*User }
```

## Caching

```go
type Cache interface {
    Get(key string) (any, bool)
    Set(key string, val any, ttl time.Duration)
    Delete(key string)
}

// Simple in-memory with expiry
type entry struct {
    val     any
    expires time.Time
}

type MemCache struct {
    mu   sync.RWMutex
    data map[string]entry
}

func (c *MemCache) Get(key string) (any, bool) {
    c.mu.RLock()
    defer c.mu.RUnlock()
    e, ok := c.data[key]
    if !ok || time.Now().After(e.expires) { return nil, false }
    return e.val, true
}
```

## Load Handling

**Circuit breaker** pattern:
```
Closed → (failures > threshold) → Open → (after timeout) → Half-Open
                                                                ↓
                                             success? → Closed | fail? → Open
```

**Backpressure**: use buffered channels as queues; drop or reject when full.

```go
type WorkQueue struct{ jobs chan Job }

func (q *WorkQueue) Submit(j Job) error {
    select {
    case q.jobs <- j:
        return nil
    default:
        return errors.New("queue full: backpressure") // shed load
    }
}
```

## Configuration Management

```go
type Config struct {
    Server   ServerConfig   `json:"server"`
    Database DatabaseConfig `json:"database"`
    Auth     AuthConfig     `json:"auth"`
}

// Load priority: defaults → config file → env vars → flags
func LoadConfig() (*Config, error) {
    cfg := defaultConfig()
    if err := loadFile(cfg, "config.json"); err != nil { ... }
    overrideFromEnv(cfg)
    return cfg, nil
}
```
