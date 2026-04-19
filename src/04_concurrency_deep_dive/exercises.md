# Module 04 Exercises

1. Launch 10 goroutines, each printing their ID. Ensure all finish before main exits.
2. Build a pipeline: generate numbers 1–10 → filter evens → square → collect results.
3. Implement a worker pool with 5 workers processing 20 jobs (each job: sleep random ms, return job*2).
4. Build a rate limiter using a buffered channel (allow 5 ops/sec).
5. Use `select` to implement a timeout wrapper for any function.
6. Write a `SafeMap[K,V]` using RWMutex: `Set`, `Get`, `Delete`, `Keys` methods.
7. Implement fan-out: send to N channels, each worker processes independently.
8. Build a semaphore using a buffered channel.
9. Use `sync.Once` to implement a thread-safe singleton config loader.
10. Write a function that runs N tasks concurrently and returns the first result (others cancelled via context).
