package main

// Full solutions to capstone extensions are in examples.go (base implementation).
// Below are the key extension solutions.

import (
	"fmt"
	"net/http"
)

// Extension 6: GET /me
func getMeHandler(w http.ResponseWriter, r *http.Request) {
	// userID is set by auth middleware
	userID := r.Context().Value("userID")
	fmt.Fprintf(w, `{"user_id":"%v"}`, userID)
}

// Extension 10: Simple metrics
type Metrics struct {
	TotalRequests int64
	TotalErrors   int64
}

func metricsMiddleware(m *Metrics) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			m.TotalRequests++
			rw := &statusWriter{ResponseWriter: w}
			next.ServeHTTP(rw, r)
			if rw.status >= 500 { m.TotalErrors++ }
		})
	}
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (sw *statusWriter) WriteHeader(status int) {
	sw.status = status
	sw.ResponseWriter.WriteHeader(status)
}
