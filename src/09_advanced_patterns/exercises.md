# Module 09 Exercises

1. Refactor the Module 06 user API using clean architecture (domain, repo, service, handler layers).
2. Implement the functional options pattern for a `Database` connection struct.
3. Write a generic `Result[T]` type that holds either a value or an error.
4. Implement a `Pipeline[T]` that chains transformation functions.
5. Build a simple DI container: `Register(name, factory)`, `Resolve(name)`.
6. Write benchmarks for string concatenation: `+` vs `strings.Builder` vs `bytes.Buffer`.
7. Profile a function with `go test -bench=. -cpuprofile=cpu.prof`.
8. Implement the decorator pattern in Go using interface wrapping.
9. Write a `Memoize[K, V](fn func(K) V) func(K) V` generic memoization function.
10. Implement a `Future[T]` type: `NewFuture(fn func() T)`, `Result() T` (blocks until done).
