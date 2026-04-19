package main

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"time"
)

// Exercise 1: HTTP server
func startServer() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})
	mux.HandleFunc("POST /echo", func(w http.ResponseWriter, r *http.Request) {
		var body any
		json.NewDecoder(r.Body).Decode(&body)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(body)
	})
	http.ListenAndServe(":8080", mux)
}

// Exercise 6: Middleware
type contextKey string
const reqIDKey contextKey = "reqID"

func withRequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := fmt.Sprintf("%d", rand.Int63())
		w.Header().Set("X-Request-ID", id)
		ctx := context.WithValue(r.Context(), reqIDKey, id)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// Exercise 8: Retry
func retry(ctx context.Context, n int, fn func() error) error {
	var err error
	for i := 0; i < n; i++ {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		err = fn()
		if err == nil { return nil }
		time.Sleep(time.Duration(i+1) * 100 * time.Millisecond)
	}
	return fmt.Errorf("after %d retries: %w", n, err)
}

func main() {
	// Exercise 5
	t, _ := time.Parse("2006-01-02", "2026-03-15")
	t = t.AddDate(0, 0, 30)
	fmt.Println(t.Format(time.RFC3339))

	// Exercise 8
	ctx := context.Background()
	attempts := 0
	err := retry(ctx, 3, func() error {
		attempts++
		if attempts < 3 { return fmt.Errorf("not ready") }
		return nil
	})
	fmt.Println("Retry result:", err, "attempts:", attempts)
}
