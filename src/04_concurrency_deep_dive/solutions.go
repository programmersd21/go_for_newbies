package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// Exercise 6: SafeMap
type SafeMap[K comparable, V any] struct {
	mu   sync.RWMutex
	data map[K]V
}

func NewSafeMap[K comparable, V any]() *SafeMap[K, V] {
	return &SafeMap[K, V]{data: make(map[K]V)}
}

func (m *SafeMap[K, V]) Set(k K, v V) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.data[k] = v
}

func (m *SafeMap[K, V]) Get(k K) (V, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	v, ok := m.data[k]
	return v, ok
}

// Exercise 8: Semaphore
type Semaphore chan struct{}

func NewSemaphore(n int) Semaphore { return make(chan struct{}, n) }
func (s Semaphore) Acquire()       { s <- struct{}{} }
func (s Semaphore) Release()       { <-s }

// Exercise 9: sync.Once singleton
type Config struct{ DSN string }
var (
	cfg     *Config
	cfgOnce sync.Once
)
func GetConfig() *Config {
	cfgOnce.Do(func() { cfg = &Config{DSN: "postgres://localhost/db"} })
	return cfg
}

// Exercise 10: first result wins
func firstResult(ctx context.Context, tasks []func() string) string {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	results := make(chan string, len(tasks))
	for _, task := range tasks {
		t := task
		go func() {
			r := t()
			select {
			case results <- r:
			case <-ctx.Done():
			}
		}()
	}
	select {
	case r := <-results:
		return r
	case <-ctx.Done():
		return ""
	}
}

func main() {
	// Exercise 1
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(id int) { defer wg.Done(); fmt.Println("goroutine", id) }(i)
	}
	wg.Wait()

	// Exercise 6
	sm := NewSafeMap[string, int]()
	sm.Set("x", 42)
	if v, ok := sm.Get("x"); ok { fmt.Println("Got:", v) }

	// Exercise 9
	c1 := GetConfig()
	c2 := GetConfig()
	fmt.Println(c1 == c2) // true — same pointer

	// Exercise 10
	tasks := []func() string{
		func() string { time.Sleep(30 * time.Millisecond); return "task1" },
		func() string { time.Sleep(10 * time.Millisecond); return "task2" },
		func() string { time.Sleep(20 * time.Millisecond); return "task3" },
	}
	fmt.Println(firstResult(context.Background(), tasks)) // task2
}
