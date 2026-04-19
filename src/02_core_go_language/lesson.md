# Module 02: Core Go Language

## Packages & Imports

Every Go file belongs to a package. `main` is special — it's the entry point.

```go
package main       // executable
package utils      // library
```

**Exported vs unexported**: Capitalize = exported (public), lowercase = unexported (private).

```go
func DoWork() {}   // exported — other packages can use
func helper() {}   // unexported — only this package
```

## Go Modules

```bash
go mod init github.com/you/myapp   # creates go.mod
go get github.com/gin-gonic/gin    # adds dependency
go mod tidy                        # remove unused deps
```

`go.mod` tracks your module path and dependencies. `go.sum` is the checksum file — never edit it manually.

## Error Handling Philosophy

Go returns errors as values — no exceptions.

**Why?** Forces you to think about failure at every step. Errors are part of the API contract.

```go
// Pattern 1: Return and check
result, err := os.Open("file.txt")
if err != nil {
    return fmt.Errorf("open file: %w", err)  // wrap with context
}

// Pattern 2: Sentinel errors
var ErrNotFound = errors.New("not found")

// Pattern 3: Custom error types
type ValidationError struct {
    Field   string
    Message string
}
func (e *ValidationError) Error() string {
    return fmt.Sprintf("validation: %s — %s", e.Field, e.Message)
}
```

**`%w` wrapping**: Lets callers use `errors.Is()` and `errors.As()` to inspect the chain.

```go
err := fmt.Errorf("db query: %w", ErrNotFound)
errors.Is(err, ErrNotFound)  // true — unwraps the chain
```

## Pointers

A pointer holds a memory address, not a value.

**Why pointers?**
1. Avoid copying large structs
2. Allow mutation of caller's data
3. Express "optional" / "nullable" values

```
Value:   [42]           Address: 0xc0000b4000
Pointer: [0xc0000b4000] → [42]
```

```go
x := 42
p := &x         // p is *int, holds address of x
fmt.Println(*p) // dereference: prints 42
*p = 100        // mutate through pointer
fmt.Println(x)  // 100 — x changed!
```

**Pass by value vs pointer:**
```go
func noMutate(x int) { x = 99 }        // caller's x unchanged
func mutate(x *int)  { *x = 99 }       // caller's x changed

// Large struct — pass pointer to avoid copy
func process(u *User) { ... }
```

**nil pointers**: Always check before dereferencing
```go
var p *int      // nil
if p != nil {
    fmt.Println(*p)
}
```

## Common Mistakes

1. Ignoring errors (`_`) in production code
2. Forgetting to wrap errors with context
3. Dereferencing nil pointers
4. Over-using pointers for small types (int, bool) — no benefit
5. Circular imports — Go forbids them, design your packages carefully
