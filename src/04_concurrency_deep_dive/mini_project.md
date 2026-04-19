# Mini Project: Concurrent Web Scraper

## Goal
Fetch multiple URLs concurrently with rate limiting and timeout.

## Features
- Worker pool (N workers)
- Rate limiting (X requests/sec)
- Per-request timeout via context
- Collect results and errors

## Architecture
```
scraper/
├── main.go
├── scraper/
│   ├── scraper.go    ← core logic
│   └── ratelimit.go  ← token bucket
```

## Core Types
```go
type Result struct {
    URL        string
    StatusCode int
    Body       string
    Error      error
}
```

## Steps
1. Build `workerPool(urls []string, workers int) []Result`
2. Add rate limiter using buffered channel ticker
3. Add `context.WithTimeout` per request
4. Use `http.Get` inside workers
5. Collect results via results channel

## Run
```bash
go run . urls.txt --workers=5 --rate=10
```
