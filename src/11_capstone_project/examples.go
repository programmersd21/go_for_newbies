package main

// This file contains the complete working implementation of the capstone.
// Run with: go run .

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"
)

// =============================================================
// DOMAIN
// =============================================================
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
	ID        string    `json:"id"`
	ProjectID string    `json:"project_id"`
	Title     string    `json:"title"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

func newID() string {
	b := make([]byte, 8)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// =============================================================
// REPOSITORIES (in-memory)
// =============================================================
type UserStore struct {
	mu    sync.RWMutex
	byID  map[string]*User
	byEmail map[string]*User
}

func NewUserStore() *UserStore {
	return &UserStore{byID: make(map[string]*User), byEmail: make(map[string]*User)}
}

func (s *UserStore) Create(_ context.Context, u *User) error {
	s.mu.Lock(); defer s.mu.Unlock()
	s.byID[u.ID] = u; s.byEmail[u.Email] = u; return nil
}

func (s *UserStore) FindByEmail(_ context.Context, email string) (*User, bool) {
	s.mu.RLock(); defer s.mu.RUnlock()
	u, ok := s.byEmail[email]; return u, ok
}

func (s *UserStore) FindByID(_ context.Context, id string) (*User, bool) {
	s.mu.RLock(); defer s.mu.RUnlock()
	u, ok := s.byID[id]; return u, ok
}

type ProjectStore struct {
	mu    sync.RWMutex
	items map[string]*Project
}

func NewProjectStore() *ProjectStore {
	return &ProjectStore{items: make(map[string]*Project)}
}

func (s *ProjectStore) Create(_ context.Context, p *Project) error {
	s.mu.Lock(); defer s.mu.Unlock()
	s.items[p.ID] = p; return nil
}

func (s *ProjectStore) List(_ context.Context, ownerID string) []*Project {
	s.mu.RLock(); defer s.mu.RUnlock()
	var out []*Project
	for _, p := range s.items { if p.OwnerID == ownerID { out = append(out, p) } }
	return out
}

// =============================================================
// AUTH (simplified — no bcrypt to keep single-file)
// =============================================================
type contextKey string
const userIDKey contextKey = "userID"

// In real app: use golang-jwt/jwt and bcrypt
func makeToken(userID, secret string) string {
	// Simplified: base64(userID:timestamp)
	return fmt.Sprintf("%s.%s.sig", userID, secret[:4])
}

func parseToken(token, secret string) (string, bool) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 || parts[2] != "sig" { return "", false }
	return parts[0], true
}

// =============================================================
// MIDDLEWARE
// =============================================================
func loggingMiddleware(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			next.ServeHTTP(w, r)
			logger.Info("request", "method", r.Method, "path", r.URL.Path, "ms", time.Since(start).Milliseconds())
		})
	}
}

func authMiddleware(secret string, users *UserStore) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			bearer := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
			userID, ok := parseToken(bearer, secret)
			if !ok {
				jsonError(w, 401, "unauthorized")
				return
			}
			if _, ok := users.FindByID(r.Context(), userID); !ok {
				jsonError(w, 401, "user not found")
				return
			}
			ctx := context.WithValue(r.Context(), userIDKey, userID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func recoveryMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				jsonError(w, 500, "internal server error")
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// =============================================================
// HELPERS
// =============================================================
func jsonOK(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func jsonError(w http.ResponseWriter, status int, msg string) {
	jsonOK(w, status, map[string]string{"error": msg})
}

// =============================================================
// HANDLERS
// =============================================================
type App struct {
	users    *UserStore
	projects *ProjectStore
	secret   string
}

func (a *App) registerRoutes(mux *http.ServeMux) {
	auth := authMiddleware(a.secret, a.users)

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		jsonOK(w, 200, map[string]string{"status": "ok"})
	})

	// Auth
	mux.HandleFunc("POST /auth/register", a.handleRegister)
	mux.HandleFunc("POST /auth/login", a.handleLogin)

	// Projects (protected)
	mux.Handle("GET /projects", auth(http.HandlerFunc(a.handleListProjects)))
	mux.Handle("POST /projects", auth(http.HandlerFunc(a.handleCreateProject)))
}

func (a *App) handleRegister(w http.ResponseWriter, r *http.Request) {
	var req struct{ Name, Email, Password string }
	json.NewDecoder(r.Body).Decode(&req)
	if req.Email == "" || req.Password == "" {
		jsonError(w, 400, "email and password required"); return
	}
	if _, ok := a.users.FindByEmail(r.Context(), req.Email); ok {
		jsonError(w, 409, "email taken"); return
	}
	u := &User{ID: newID(), Name: req.Name, Email: req.Email, PasswordHash: req.Password, CreatedAt: time.Now()}
	a.users.Create(r.Context(), u)
	jsonOK(w, 201, u)
}

func (a *App) handleLogin(w http.ResponseWriter, r *http.Request) {
	var req struct{ Email, Password string }
	json.NewDecoder(r.Body).Decode(&req)
	u, ok := a.users.FindByEmail(r.Context(), req.Email)
	if !ok || u.PasswordHash != req.Password {
		jsonError(w, 401, "invalid credentials"); return
	}
	jsonOK(w, 200, map[string]string{"token": makeToken(u.ID, a.secret)})
}

func (a *App) handleListProjects(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(userIDKey).(string)
	jsonOK(w, 200, a.projects.List(r.Context(), userID))
}

func (a *App) handleCreateProject(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(userIDKey).(string)
	var req struct{ Name string }
	json.NewDecoder(r.Body).Decode(&req)
	if req.Name == "" { jsonError(w, 400, "name required"); return }
	p := &Project{ID: newID(), Name: req.Name, OwnerID: userID, CreatedAt: time.Now()}
	a.projects.Create(r.Context(), p)
	jsonOK(w, 201, p)
}

// =============================================================
// MAIN
// =============================================================
func main() {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" { secret = "dev-secret" }
	port := os.Getenv("PORT")
	if port == "" { port = "8080" }

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

	app := &App{
		users:    NewUserStore(),
		projects: NewProjectStore(),
		secret:   secret,
	}

	mux := http.NewServeMux()
	app.registerRoutes(mux)

	var handler http.Handler = mux
	handler = loggingMiddleware(logger)(handler)
	handler = recoveryMiddleware(handler)

	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      handler,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		logger.Info("TaskFlow API starting", "port", port)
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
	logger.Info("server stopped gracefully")
}
