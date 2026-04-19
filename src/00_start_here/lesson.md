# Module 00: Start Here

## What is Go?

Go (Golang) is a statically-typed, compiled language built at Google in 2009. It's designed for:
- **Simplicity**: small spec, few keywords
- **Speed**: compiles to native binary, fast startup
- **Concurrency**: goroutines are built into the language
- **Reliability**: strong typing + explicit error handling

## Why Go for Backend?

- Handles millions of concurrent connections efficiently
- Single binary deploys (no runtime dependency)
- Used by: Docker, Kubernetes, Cloudflare, Uber, Stripe

## Setup

```bash
# 1. Install Go 1.22+
# https://go.dev/dl/

# 2. Verify
go version

# 3. Create your first module
mkdir hello && cd hello
go mod init hello
```

## Your First Program

```go
package main

import "fmt"

func main() {
    fmt.Println("Hello, Go!")
}
```

```bash
go run main.go
go build -o hello main.go
./hello
```

## Go Toolchain Essentials

| Command | Purpose |
|---------|---------|
| `go run` | Compile + run |
| `go build` | Compile to binary |
| `go test` | Run tests |
| `go fmt` | Format code |
| `go vet` | Static analysis |
| `go mod tidy` | Clean dependencies |

## Mental Model: How Go Compiles

Source → Parser → Type checker → SSA → Machine code → Binary

No VM, no interpreter. Your code becomes native machine instructions.
