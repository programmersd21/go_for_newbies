package main

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"sync"
	"time"
)

// =============================================================
// PROJECT 2: URL Shortener — Full Implementation
// =============================================================

const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

func generateCode(n int) (string, error) {
	b := make([]byte, n)
	for i := range b {
		idx, err := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
		if err != nil { return "", err }
		b[i] = charset[idx.Int64()]
	}
	return string(b), nil
}

type URLEntry struct {
	Original  string    `json:"original"`
	Code      string    `json:"code"`
	CreatedAt time.Time `json:"created_at"`
	Visits    int       `json:"visits"`
}

type URLStore struct {
	mu    sync.RWMutex
	byCode map[string]*URLEntry
}

func NewURLStore() *URLStore {
	return &URLStore{byCode: make(map[string]*URLEntry)}
}

func (s *URLStore) Create(url string) (*URLEntry, error) {
	code, err := generateCode(6)
	if err != nil { return nil, err }
	s.mu.Lock()
	defer s.mu.Unlock()
	entry := &URLEntry{Original: url, Code: code, CreatedAt: time.Now()}
	s.byCode[code] = entry
	return entry, nil
}

func (s *URLStore) Get(code string) (*URLEntry, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	e, ok := s.byCode[code]
	if ok { e.Visits++ }
	return e, ok
}

type URLHandler struct{ store *URLStore }

func (h *URLHandler) Shorten(w http.ResponseWriter, r *http.Request) {
	var req struct { URL string `json:"url"` }
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.URL == "" {
		http.Error(w, `{"error":"invalid request"}`, 400)
		return
	}
	entry, err := h.store.Create(req.URL)
	if err != nil {
		http.Error(w, `{"error":"internal error"}`, 500)
		return
	}
	resp := map[string]string{
		"code":  entry.Code,
		"short": fmt.Sprintf("http://localhost:8080/%s", entry.Code),
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(201)
	json.NewEncoder(w).Encode(resp)
}

func (h *URLHandler) Redirect(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")
	entry, ok := h.store.Get(code)
	if !ok {
		http.NotFound(w, r)
		return
	}
	http.Redirect(w, r, entry.Original, http.StatusMovedPermanently)
}

func (h *URLHandler) Stats(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")
	entry, ok := h.store.Get(code)
	if !ok {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(entry)
}

func main() {
	store := NewURLStore()
	h := &URLHandler{store: store}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /shorten", h.Shorten)
	mux.HandleFunc("GET /{code}", h.Redirect)
	mux.HandleFunc("GET /stats/{code}", h.Stats)

	fmt.Println("URL Shortener running on :8080")
	fmt.Println("Test: curl -X POST localhost:8080/shorten -d '{\"url\":\"https://go.dev\"}'")
	http.ListenAndServe(":8080", mux)
}
