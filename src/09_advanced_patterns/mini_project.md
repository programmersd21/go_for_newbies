# Mini Project: Plugin-based Middleware System

## Goal
A composable HTTP middleware framework using functional options and clean architecture.

## Features
- Chain middleware: logging, auth, rate-limit, tracing
- Each middleware is independently configurable
- Functional options for each middleware

## Architecture
```
middleware/
├── main.go
├── middleware/
│   ├── chain.go      ← compose middlewares
│   ├── logging.go    ← structured logging
│   ├── auth.go       ← JWT validation
│   ├── ratelimit.go  ← token bucket
│   └── tracing.go    ← request ID
```

## Usage
```go
chain := middleware.New(
    middleware.Logging(middleware.WithJSON()),
    middleware.Auth(middleware.WithSecret("...")),
    middleware.RateLimit(middleware.WithRate(100)),
)
http.ListenAndServe(":8080", chain.Wrap(myHandler))
```

## Steps
1. Define `Middleware` type and `Chain` struct
2. Implement each middleware with options
3. Add `Wrap(http.Handler) http.Handler`
4. Test with a simple handler
