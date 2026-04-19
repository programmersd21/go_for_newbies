# Module 04: Concurrency Deep Dive

## The Go Concurrency Model

Go uses **CSP (Communicating Sequential Processes)**.

> "Don't communicate by sharing memory; share memory by communicating."

Two primitives:
- **Goroutines**: lightweight threads (2KB stack, grows dynamically)
- **Channels**: typed conduits for communication between goroutines

## Goroutines

```go
go func() {
    fmt.Println("running concurrently")
}()

go doWork(data)   // any function call
```

Go's scheduler (GOMAXPROCS) multiplexes goroutines onto OS threads. You can run millions of goroutines.

**WaitGroup** — wait for goroutines to finish:
```go
var wg sync.WaitGroup
for i := 0; i < 5; i++ {
    wg.Add(1)
    go func(i int) {
        defer wg.Done()
        fmt.Println(i)
    }(i)
}
wg.Wait()
```

## Channels

```go
ch := make(chan int)        // unbuffered — sender blocks until receiver ready
ch := make(chan int, 10)    // buffered  — sender blocks only when full

ch <- 42     // send
v := <-ch    // receive
close(ch)    // signal no more values

// Range over channel (until closed)
for v := range ch { fmt.Println(v) }
```

**Unbuffered**: synchronization point — both goroutines meet at the channel.
**Buffered**: decouples sender/receiver up to capacity.

## Select

```go
select {
case msg := <-ch1:
    fmt.Println("from ch1:", msg)
case msg := <-ch2:
    fmt.Println("from ch2:", msg)
case <-time.After(1 * time.Second):
    fmt.Println("timeout!")
default:
    fmt.Println("no message ready")
}
```

## Worker Pool Pattern

```go
func workerPool(jobs <-chan Job, results chan<- Result, n int) {
    var wg sync.WaitGroup
    for i := 0; i < n; i++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            for job := range jobs {
                results <- process(job)
            }
        }()
    }
    wg.Wait()
    close(results)
}
```

## Fan-Out / Fan-In

```go
// Fan-out: distribute work to N workers
func fanOut(in <-chan int, n int) []<-chan int {
    outs := make([]<-chan int, n)
    for i := range outs {
        outs[i] = worker(in)
    }
    return outs
}

// Fan-in: merge N channels into one
func fanIn(cs ...<-chan int) <-chan int {
    out := make(chan int)
    var wg sync.WaitGroup
    for _, c := range cs {
        wg.Add(1)
        go func(c <-chan int) {
            defer wg.Done()
            for v := range c { out <- v }
        }(c)
    }
    go func() { wg.Wait(); close(out) }()
    return out
}
```

## Race Conditions

A race condition occurs when two goroutines access shared memory concurrently and at least one writes.

```bash
go run -race main.go   # always test with race detector
```

**Fix with Mutex:**
```go
type SafeCounter struct {
    mu    sync.Mutex
    count int
}

func (c *SafeCounter) Inc() {
    c.mu.Lock()
    defer c.mu.Unlock()
    c.count++
}
```

**Fix with atomic:**
```go
var count int64
atomic.AddInt64(&count, 1)
```

## sync Primitives

| Primitive | Use Case |
|-----------|---------|
| `sync.Mutex` | Exclusive access to shared data |
| `sync.RWMutex` | Multiple readers OR one writer |
| `sync.WaitGroup` | Wait for goroutines to finish |
| `sync.Once` | Run something exactly once (init) |
| `sync.Pool` | Reuse allocated objects |

## Context (CRITICAL)

Context propagates cancellation, deadlines, and values through call chains.

```go
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()   // always call cancel to free resources!

result, err := db.QueryContext(ctx, "SELECT ...")
// If 5s passes, ctx.Done() fires, query cancels
```
