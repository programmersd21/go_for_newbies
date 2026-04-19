# Module 05 Exercises

1. Build an HTTP server with endpoints: `GET /health`, `POST /echo` (return request body as JSON).
2. Write a function that reads a JSON file of users and returns `[]User`.
3. Write `downloadFile(ctx context.Context, url, dest string) error` with timeout.
4. Create a ticker that logs "tick" every second, stops after 5 ticks.
5. Parse `"2026-03-15"` to `time.Time`, add 30 days, format as RFC3339.
6. Build an HTTP middleware that adds a request ID header and logs the request.
7. Write a JSON encoder that streams a large slice without loading it all into memory.
8. Build a retry function: `retry(ctx, n int, fn func() error) error`.
9. Use `context.WithValue` to pass a request ID through a call chain.
10. Write a file watcher using polling every 1 second with context cancellation.
