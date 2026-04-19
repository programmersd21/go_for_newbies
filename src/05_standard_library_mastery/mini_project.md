# Mini Project: HTTP Proxy with Logging

## Goal
An HTTP proxy that forwards requests, adds tracing headers, and logs each request.

## Features
- Forward GET requests to target URL
- Add X-Request-ID header
- Log: method, path, status, latency
- 10s timeout per request

## Architecture
```
proxy/
├── main.go
└── middleware/
    ├── logger.go
    └── tracing.go
```

## Steps
1. Build proxy handler using `http.ReverseProxy`
2. Add middleware chain: tracing → logging → proxy
3. Context carries request ID
4. Log structured output: `{"method":"GET","path":"/","status":200,"ms":45}`

## Run
```bash
TARGET=https://httpbin.org go run . --port=8080
```
