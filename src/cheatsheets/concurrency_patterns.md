# Concurrency Patterns Cheatsheet

## Worker Pool
```go
func pool(jobs <-chan int, n int) <-chan int {
    results := make(chan int, n)
    var wg sync.WaitGroup
    for i := 0; i < n; i++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            for j := range jobs { results <- j * 2 }
        }()
    }
    go func() { wg.Wait(); close(results) }()
    return results
}
```

## Pipeline
```go
stage1 := generate(1, 2, 3)
stage2 := transform(stage1)
for v := range stage2 { fmt.Println(v) }
```

## Fan-Out / Fan-In
```go
// Fan-out: 1 input → N outputs
// Fan-in:  N inputs → 1 output
```

## Timeout
```go
select {
case res := <-work():
    use(res)
case <-time.After(5 * time.Second):
    return errors.New("timeout")
}
```

## Cancellation
```go
ctx, cancel := context.WithCancel(ctx)
defer cancel()
// Pass ctx to all goroutines
// Check <-ctx.Done()
```

## Semaphore (limit concurrency)
```go
sem := make(chan struct{}, 10)
sem <- struct{}{}      // acquire
defer func() { <-sem }() // release
```

## Once (safe init)
```go
var instance *DB
var once sync.Once
func Get() *DB {
    once.Do(func() { instance = connect() })
    return instance
}
```

## Avoid goroutine leaks
```go
// Always provide an exit path
func worker(ctx context.Context, ch <-chan int) {
    for {
        select {
        case v, ok := <-ch:
            if !ok { return }
            process(v)
        case <-ctx.Done():
            return
        }
    }
}
```
