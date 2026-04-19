# Module 09: Advanced Patterns

## Dependency Injection

Don't use global state. Pass dependencies explicitly.

```go
// Bad: global DB
var db *sql.DB

// Good: injected dependency
type Server struct {
    db     *sql.DB
    cache  Cache
    logger *slog.Logger
    config *Config
}

func NewServer(db *sql.DB, cache Cache, logger *slog.Logger, cfg *Config) *Server {
    return &Server{db: db, cache: cache, logger: logger, config: cfg}
}
```

**Why?** Testable (swap real DB for mock), explicit (no hidden globals), composable.

## Clean Architecture

```
HTTP Handler → Use Case → Repository → Database
     ↑              ↑           ↑
 Delivery       Business     Data
  Layer           Layer       Layer
```

Each layer only depends inward. Inner layers know nothing about outer layers.

```go
// Domain (innermost — no dependencies)
type User struct { ID int; Name string; Email string }

// Repository interface (defined in domain)
type UserRepository interface {
    Save(ctx context.Context, u *User) error
    FindByID(ctx context.Context, id int) (*User, error)
}

// Use Case (business logic)
type UserService struct { repo UserRepository }

func (s *UserService) Register(ctx context.Context, name, email string) (*User, error) {
    // business rules here
    u := &User{Name: name, Email: email}
    return u, s.repo.Save(ctx, u)
}

// Repository implementation (outermost — knows about DB)
type PostgresUserRepo struct { db *sql.DB }
func (r *PostgresUserRepo) Save(ctx context.Context, u *User) error { ... }

// Handler (outermost — knows about HTTP)
type UserHandler struct { svc *UserService }
func (h *UserHandler) Register(w http.ResponseWriter, r *http.Request) { ... }
```

## Functional Options Pattern

```go
type Server struct {
    addr    string
    timeout time.Duration
    maxConn int
}

type Option func(*Server)

func WithTimeout(d time.Duration) Option { return func(s *Server) { s.timeout = d } }
func WithMaxConn(n int) Option           { return func(s *Server) { s.maxConn = n } }
func WithAddr(addr string) Option        { return func(s *Server) { s.addr = addr } }

func NewServer(opts ...Option) *Server {
    s := &Server{addr: ":8080", timeout: 30 * time.Second, maxConn: 100}
    for _, opt := range opts { opt(s) }
    return s
}

// Usage
srv := NewServer(WithAddr(":9090"), WithTimeout(10*time.Second))
```

## Performance Optimization

### sync.Pool — reuse allocations
```go
var bufPool = sync.Pool{
    New: func() any { return new(bytes.Buffer) },
}

func processRequest() {
    buf := bufPool.Get().(*bytes.Buffer)
    buf.Reset()
    defer bufPool.Put(buf)
    // use buf ...
}
```

### Avoid allocations in hot paths
```go
// Bad: allocates []byte every call
func process(data string) string {
    return strings.ToUpper(data)
}

// Better: reuse buffer
var sb strings.Builder
func process(data string, sb *strings.Builder) string {
    sb.Reset()
    for _, ch := range data {
        sb.WriteRune(unicode.ToUpper(ch))
    }
    return sb.String()
}
```

### Profiling
```bash
go test -cpuprofile=cpu.prof -bench=.
go tool pprof cpu.prof
# In pprof: top, web, list FunctionName
```

## Memory Allocation Awareness

```go
// Escape analysis: does this escape to heap?
go build -gcflags="-m" ./...

// Pre-allocate slices when size known
s := make([]int, 0, 1000)  // len=0, cap=1000

// Use arrays for small fixed collections
var arr [4]byte  // stack allocated
```
