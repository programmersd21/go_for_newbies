package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// --- Circuit Breaker ---
type State int

const (
	StateClosed State = iota
	StateOpen
	StateHalfOpen
)

type CircuitBreaker struct {
	mu           sync.Mutex
	state        State
	failures     int
	threshold    int
	resetTimeout time.Duration
	lastFailure  time.Time
}

func NewCircuitBreaker(threshold int, resetTimeout time.Duration) *CircuitBreaker {
	return &CircuitBreaker{threshold: threshold, resetTimeout: resetTimeout}
}

func (cb *CircuitBreaker) Call(fn func() error) error {
	cb.mu.Lock()
	switch cb.state {
	case StateOpen:
		if time.Since(cb.lastFailure) > cb.resetTimeout {
			cb.state = StateHalfOpen
		} else {
			cb.mu.Unlock()
			return errors.New("circuit open")
		}
	}
	cb.mu.Unlock()

	err := fn()

	cb.mu.Lock()
	defer cb.mu.Unlock()
	if err != nil {
		cb.failures++
		cb.lastFailure = time.Now()
		if cb.failures >= cb.threshold { cb.state = StateOpen }
		return err
	}
	cb.failures = 0
	cb.state = StateClosed
	return nil
}

// --- Cache with TTL ---
type entry struct {
	val     any
	expires time.Time
}

type MemCache struct {
	mu   sync.RWMutex
	data map[string]entry
}

func NewMemCache() *MemCache { return &MemCache{data: make(map[string]entry)} }

func (c *MemCache) Set(key string, val any, ttl time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.data[key] = entry{val, time.Now().Add(ttl)}
}

func (c *MemCache) Get(key string) (any, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	e, ok := c.data[key]
	if !ok || time.Now().After(e.expires) { return nil, false }
	return e.val, true
}

// --- Work Queue with backpressure ---
type Job struct{ ID int }

type WorkQueue struct {
	jobs    chan Job
	workers int
	dropped int64
}

func NewWorkQueue(size, workers int) *WorkQueue {
	q := &WorkQueue{jobs: make(chan Job, size), workers: workers}
	for i := 0; i < workers; i++ {
		go func() {
			for j := range q.jobs {
				time.Sleep(10 * time.Millisecond) // simulate work
				fmt.Printf("processed job %d\n", j.ID)
			}
		}()
	}
	return q
}

func (q *WorkQueue) Submit(j Job) error {
	select {
	case q.jobs <- j:
		return nil
	default:
		atomic.AddInt64(&q.dropped, 1)
		return errors.New("queue full")
	}
}

func main() {
	// Circuit breaker
	cb := NewCircuitBreaker(3, 100*time.Millisecond)
	calls := 0
	for i := 0; i < 6; i++ {
		err := cb.Call(func() error {
			calls++
			if calls <= 3 { return errors.New("service down") }
			return nil
		})
		fmt.Printf("call %d: %v\n", i+1, err)
	}

	// Cache
	cache := NewMemCache()
	cache.Set("user:1", map[string]string{"name": "Alice"}, 1*time.Second)
	if v, ok := cache.Get("user:1"); ok {
		fmt.Println("Cache hit:", v)
	}

	// Work queue
	q := NewWorkQueue(5, 2)
	for i := 1; i <= 8; i++ {
		if err := q.Submit(Job{ID: i}); err != nil {
			fmt.Printf("job %d dropped: %v\n", i, err)
		}
	}
	time.Sleep(200 * time.Millisecond)
	fmt.Printf("Total dropped: %d\n", atomic.LoadInt64(&q.dropped))

	_ = context.Background()
}
