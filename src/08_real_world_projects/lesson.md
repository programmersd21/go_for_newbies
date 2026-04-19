# Module 08: Real-World Projects

This module contains 5 full projects from beginner to advanced. Each has its own folder.

## Projects

| # | Project | Difficulty | Key Skills |
|---|---------|------------|-----------|
| 1 | CLI Todo App | Beginner | CLI, JSON, file I/O |
| 2 | URL Shortener API | Intermediate | REST, maps, routing |
| 3 | File Upload Service | Intermediate | multipart, streaming |
| 4 | Real-time Chat Server | Advanced | WebSocket, goroutines, channels |
| 5 | Mini Microservice System | Advanced | HTTP services, service discovery |

## How to Approach Each Project

1. Read the architecture section fully
2. Implement incrementally — get it working, then improve
3. Add error handling last (but don't skip it)
4. Write at least one test per handler
5. Consider scaling implications listed at the end

## Testing Strategy

```bash
# Run with race detector — always
go test -race ./...

# Coverage
go test -cover ./...
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```
