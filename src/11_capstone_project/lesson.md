# Module 11: Capstone Project — Production Backend System

## Project: TaskFlow API

A professional task management backend with authentication, real-time updates, and clean architecture.

## Features
- User registration + JWT auth
- Projects + Tasks CRUD
- Task assignment and status tracking
- Context cancellation throughout
- Structured logging with slog
- Config from env vars
- Graceful shutdown
- Clean architecture

## System Architecture

```
┌─────────────────────────────────────────────────────────┐
│                    HTTP Layer (:8080)                    │
│  POST /auth/register  POST /auth/login                  │
│  GET/POST /projects   GET/POST /projects/{id}/tasks     │
│  PATCH /tasks/{id}    DELETE /tasks/{id}                │
└─────────────────────────────────────────────────────────┘
              ↓ calls
┌─────────────────────────────────────────────────────────┐
│                   Service Layer                          │
│  AuthService  ProjectService  TaskService               │
└─────────────────────────────────────────────────────────┘
              ↓ calls
┌─────────────────────────────────────────────────────────┐
│                 Repository Layer                         │
│  UserRepo  ProjectRepo  TaskRepo                        │
└─────────────────────────────────────────────────────────┘
              ↓ calls
┌─────────────────────────────────────────────────────────┐
│              Storage (in-memory or Postgres)             │
└─────────────────────────────────────────────────────────┘
```

## Folder Structure

```
taskflow/
├── cmd/
│   └── server/
│       └── main.go          ← entry point
├── internal/
│   ├── config/
│   │   └── config.go        ← env var config
│   ├── domain/
│   │   └── types.go         ← User, Project, Task types
│   ├── repository/
│   │   ├── interface.go     ← repo interfaces
│   │   └── memory/
│   │       └── store.go     ← in-memory impl
│   ├── service/
│   │   ├── auth.go
│   │   ├── project.go
│   │   └── task.go
│   ├── handler/
│   │   ├── auth.go
│   │   ├── project.go
│   │   └── task.go
│   └── middleware/
│       ├── auth.go
│       ├── logging.go
│       └── recovery.go
├── go.mod
└── README.md
```

## Build Steps

### Step 1: Domain Types

```go
type User struct {
    ID           string    `json:"id"`
    Name         string    `json:"name"`
    Email        string    `json:"email"`
    PasswordHash string    `json:"-"`
    CreatedAt    time.Time `json:"created_at"`
}

type Project struct {
    ID        string    `json:"id"`
    Name      string    `json:"name"`
    OwnerID   string    `json:"owner_id"`
    CreatedAt time.Time `json:"created_at"`
}

type Task struct {
    ID          string     `json:"id"`
    ProjectID   string     `json:"project_id"`
    Title       string     `json:"title"`
    Description string     `json:"description"`
    Status      TaskStatus `json:"status"`
    AssigneeID  string     `json:"assignee_id,omitempty"`
    CreatedAt   time.Time  `json:"created_at"`
    UpdatedAt   time.Time  `json:"updated_at"`
}

type TaskStatus string
const (
    StatusTodo       TaskStatus = "todo"
    StatusInProgress TaskStatus = "in_progress"
    StatusDone       TaskStatus = "done"
)
```

### Step 2: Repository Interfaces

```go
type UserRepository interface {
    Create(ctx context.Context, u *User) error
    FindByID(ctx context.Context, id string) (*User, error)
    FindByEmail(ctx context.Context, email string) (*User, error)
}

type ProjectRepository interface {
    Create(ctx context.Context, p *Project) error
    FindByID(ctx context.Context, id string) (*Project, error)
    FindByOwner(ctx context.Context, ownerID string) ([]*Project, error)
    Delete(ctx context.Context, id string) error
}

type TaskRepository interface {
    Create(ctx context.Context, t *Task) error
    FindByID(ctx context.Context, id string) (*Task, error)
    FindByProject(ctx context.Context, projectID string) ([]*Task, error)
    Update(ctx context.Context, t *Task) error
    Delete(ctx context.Context, id string) error
}
```

### Step 3: Auth Service

```go
type AuthService struct {
    users  UserRepository
    secret string
}

func (s *AuthService) Register(ctx context.Context, name, email, password string) (*User, error) {
    // 1. Check email not taken
    // 2. Hash password with bcrypt
    // 3. Create user
    // 4. Return user (no password)
}

func (s *AuthService) Login(ctx context.Context, email, password string) (string, error) {
    // 1. Find user by email
    // 2. Compare password hash
    // 3. Generate JWT
    // 4. Return token
}

func (s *AuthService) ValidateToken(token string) (string, error) {
    // Parse JWT, return user ID
}
```

### Step 4: Config System

```go
type Config struct {
    Port      string
    JWTSecret string
    LogLevel  string
}

func Load() *Config {
    return &Config{
        Port:      getEnv("PORT", "8080"),
        JWTSecret: getEnv("JWT_SECRET", "dev-secret-change-in-prod"),
        LogLevel:  getEnv("LOG_LEVEL", "info"),
    }
}

func getEnv(key, fallback string) string {
    if v := os.Getenv(key); v != "" { return v }
    return fallback
}
```

### Step 5: Middleware Chain

```go
func buildMiddleware(cfg *Config) []Middleware {
    return []Middleware{
        RecoveryMiddleware(),     // catch panics
        LoggingMiddleware(cfg),   // structured request logging
        // AuthMiddleware on protected routes
    }
}
```

### Step 6: Main

```go
func main() {
    cfg := config.Load()

    // Setup logger
    logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

    // Setup stores
    userRepo   := memory.NewUserStore()
    projectRepo := memory.NewProjectStore()
    taskRepo    := memory.NewTaskStore()

    // Setup services
    authSvc    := service.NewAuthService(userRepo, cfg.JWTSecret)
    projectSvc := service.NewProjectService(projectRepo)
    taskSvc    := service.NewTaskService(taskRepo, projectRepo)

    // Setup handlers
    authHandler    := handler.NewAuthHandler(authSvc)
    projectHandler := handler.NewProjectHandler(projectSvc)
    taskHandler    := handler.NewTaskHandler(taskSvc)

    // Routes
    mux := http.NewServeMux()
    authHandler.Register(mux)
    projectHandler.Register(mux, middleware.Auth(authSvc))
    taskHandler.Register(mux, middleware.Auth(authSvc))

    // Server
    srv := &http.Server{
        Addr:         ":" + cfg.Port,
        Handler:      middleware.Logging(logger)(mux),
        ReadTimeout:  10 * time.Second,
        WriteTimeout: 30 * time.Second,
        IdleTimeout:  60 * time.Second,
    }

    // Graceful shutdown
    go func() {
        logger.Info("server starting", "port", cfg.Port)
        if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
            logger.Error("server error", "error", err)
        }
    }()

    quit := make(chan os.Signal, 1)
    signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
    <-quit

    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()
    srv.Shutdown(ctx)
    logger.Info("server stopped")
}
```
