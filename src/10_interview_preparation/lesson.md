# Module 10: Interview Preparation

## Top 50 Go Interview Questions

### Language Fundamentals

**1. What are goroutines and how do they differ from OS threads?**
Goroutines are lightweight (2KB initial stack), managed by Go's scheduler. OS threads are ~1MB. You can run millions of goroutines; the scheduler multiplexes them onto a small thread pool using M:N scheduling.

**2. What is the difference between buffered and unbuffered channels?**
Unbuffered: sender blocks until receiver is ready — synchronization point. Buffered: sender blocks only when full — decouples producer/consumer.

**3. Explain Go's error handling philosophy.**
Errors are values returned explicitly. No exceptions. Forces error handling at call site. Use `fmt.Errorf("%w", err)` to wrap, `errors.Is`/`errors.As` to inspect.

**4. What is defer and when does it execute?**
Deferred functions run when the surrounding function returns (any return: normal, panic, or explicit). LIFO order. Used for cleanup: `defer file.Close()`, `defer mu.Unlock()`.

**5. What is the zero value?**
Every type's default when declared without initialization. int→0, string→"", bool→false, pointer→nil, slice→nil, map→nil.

**6. Explain interfaces in Go.**
Implicit satisfaction — any type implementing all methods satisfies an interface. No `implements` keyword. Enables polymorphism and testability.

**7. What is the difference between a method and a function?**
Methods have a receiver (value or pointer). Functions don't. Pointer receivers enable mutation; value receivers get a copy.

**8. When would you use a pointer receiver vs value receiver?**
Pointer when: mutating state, large struct (avoid copy), consistency with other methods. Value when: small immutable types.

**9. Explain `make` vs `new`.**
`new(T)` allocates zeroed T, returns *T. `make(T, ...)` initializes slices, maps, channels — returns T (not pointer). Never use `new` for maps/slices.

**10. What is a nil interface vs a nil pointer?**
A nil pointer assigned to an interface is NOT nil — the interface has type info but nil value. `(*T)(nil)` stored in an interface gives `interface != nil` but `v.(*T) == nil`.

### Concurrency

**11. What is a race condition? How do you detect it?**
Two goroutines accessing shared memory concurrently, at least one writing. Detect with `go run -race` or `go test -race`. Fix with mutex or channels.

**12. What is select?**
Waits on multiple channel operations. Picks whichever is ready (random if multiple). Use `default` for non-blocking. Use `time.After` for timeout.

**13. What is sync.WaitGroup?**
Tracks goroutine completion. `Add(n)`, `Done()`, `Wait()`. Must call `Add` before starting goroutine.

**14. When would you use a mutex vs a channel?**
Mutex: protecting shared state. Channel: passing data, signaling, pipeline. Rule: "Use channels to orchestrate; mutexes to guard."

**15. Explain context and why it's important.**
Carries cancellation, deadline, and values through call chains. Every blocking operation should accept `ctx context.Context`. Propagates cancellation automatically.

**16. What is a goroutine leak?**
A goroutine that never terminates. Common cause: blocked channel read with no sender. Fix: use context for cancellation; always ensure goroutines can exit.

**17. What does GOMAXPROCS do?**
Sets number of OS threads for goroutine execution. Default = number of CPU cores. Changing it only helps CPU-bound work.

**18. Explain the memory model: happens-before.**
A send on a channel happens-before the corresponding receive. `sync.WaitGroup.Done` happens-before `Wait` returns. `sync.Once.Do` happens-before any read.

### Backend

**19. How would you structure a Go REST API?**
Clean architecture: handler → service → repository. Separate concerns. Use interfaces for testability. Dependency injection.

**20. How does HTTP handler routing work in Go 1.22+?**
`http.NewServeMux()` with method+path patterns: `"GET /users/{id}"`. Path values via `r.PathValue("id")`.

**21. What is middleware in Go HTTP?**
A function `func(http.Handler) http.Handler`. Wraps handlers to add cross-cutting concerns: auth, logging, rate limiting.

**22. How would you handle database connections?**
Use `database/sql` with connection pool. Set `MaxOpenConns`, `MaxIdleConns`, `ConnMaxLifetime`. Always pass `context.Context` to queries.

**23. How do you write testable Go code?**
Depend on interfaces, not concrete types. Use dependency injection. Use `httptest.NewServer` for HTTP. Use table-driven tests.

**24. What is the `internal` package?**
Code in `internal/` can only be imported by code in the same module subtree. Enforces encapsulation.

**25. How would you implement graceful shutdown?**
Listen for SIGTERM/SIGINT. Call `srv.Shutdown(ctx)` with timeout. It drains in-flight requests before stopping.

### Data Structures & Algorithms

**26-30: Common complexity questions**
- Map lookup: O(1) average
- Slice append amortized: O(1); worst case O(n) when resize
- Binary search on sorted slice: O(log n)
- String concatenation in loop: O(n²) — use `strings.Builder`
- Channel send/receive: O(1)

### Advanced

**31. What are generics in Go?**
Type parameters added in Go 1.18. `func Map[T, U any](s []T, f func(T) U) []U`. Use when same logic works for multiple types.

**32. Explain escape analysis.**
Compiler decides if variable lives on stack or heap. Heap = GC pressure. Check with `go build -gcflags="-m"`.

**33. What is sync.Pool?**
Cache of objects for reuse. Reduces GC pressure in high-throughput code. Pool can be cleared at any GC cycle.

**34. What is a memory leak in Go?**
Goroutine leaks, unbounded maps/slices, circular references via closures, CGo-held memory.

**35. How does Go GC work?**
Tri-color mark-and-sweep, concurrent (runs alongside your code). GC triggers at ~2× live heap. Tune with `GOGC` env var.

---
*(Questions 36-50 in exercises.md)*
