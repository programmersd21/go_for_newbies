package main

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

func main() {
	basicGoroutine()
	channelDemo()
	workerPoolDemo()
	mutexDemo()
	contextDemo()
}

func basicGoroutine() {
	fmt.Println("=== Goroutines ===")
	var wg sync.WaitGroup
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			time.Sleep(time.Duration(id) * 10 * time.Millisecond)
			fmt.Printf("worker %d done\n", id)
		}(i)
	}
	wg.Wait()
}

func channelDemo() {
	fmt.Println("=== Channels ===")

	// Pipeline: generate → square → print
	gen := func(nums ...int) <-chan int {
		out := make(chan int)
		go func() {
			for _, n := range nums { out <- n }
			close(out)
		}()
		return out
	}

	square := func(in <-chan int) <-chan int {
		out := make(chan int)
		go func() {
			for n := range in { out <- n * n }
			close(out)
		}()
		return out
	}

	for v := range square(gen(2, 3, 4, 5)) {
		fmt.Print(v, " ")
	}
	fmt.Println()
}

func workerPoolDemo() {
	fmt.Println("=== Worker Pool ===")
	jobs := make(chan int, 10)
	results := make(chan int, 10)

	// 3 workers
	var wg sync.WaitGroup
	for w := 0; w < 3; w++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := range jobs {
				results <- j * j
			}
		}(w)
	}

	// Send 9 jobs
	for j := 1; j <= 9; j++ { jobs <- j }
	close(jobs)

	go func() { wg.Wait(); close(results) }()

	for r := range results {
		fmt.Print(r, " ")
	}
	fmt.Println()
}

func mutexDemo() {
	fmt.Println("=== Mutex vs Atomic ===")

	// Mutex counter
	var mu sync.Mutex
	counter := 0
	var wg sync.WaitGroup
	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			mu.Lock()
			counter++
			mu.Unlock()
		}()
	}
	wg.Wait()
	fmt.Println("Mutex counter:", counter)

	// Atomic counter
	var atomicCount int64
	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			atomic.AddInt64(&atomicCount, 1)
		}()
	}
	wg.Wait()
	fmt.Println("Atomic counter:", atomicCount)
}

func contextDemo() {
	fmt.Println("=== Context ===")
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	result := make(chan string, 1)
	go func() {
		time.Sleep(100 * time.Millisecond) // slower than timeout
		result <- "done"
	}()

	select {
	case r := <-result:
		fmt.Println("Got result:", r)
	case <-ctx.Done():
		fmt.Println("Timed out:", ctx.Err())
	}
}
