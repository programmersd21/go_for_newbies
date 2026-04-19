# Module 07 Exercises

1. Implement a `Repository` interface for `Post` with CRUD methods. Provide memory + (stub) DB implementations.
2. Add `GetAll` with filtering: `filter func(*Post) bool`.
3. Build a `RetryWithBackoff(n int, base time.Duration, fn func() error) error`.
4. Implement a `RateLimiter` (token bucket): `Allow() bool`, refills N tokens/second.
5. Build an LRU cache (fixed capacity, evict least recently used).
6. Design a `ServiceLocator` pattern: register services by name, retrieve by type.
7. Write a health check system: multiple `Checker` implementations, aggregate status.
8. Implement a `Pub/Sub` system: `Subscribe(topic)`, `Publish(topic, msg)`.
9. Write a config system that reads JSON file + env var overrides.
10. Design a simple connection pool for a mock "database" connection.
