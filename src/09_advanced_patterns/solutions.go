package main

import (
	"fmt"
	"sync"
)

// Exercise 3: Result type
type Result[T any] struct {
	value T
	err   error
}

func Ok[T any](v T) Result[T]        { return Result[T]{value: v} }
func Err[T any](e error) Result[T]   { return Result[T]{err: e} }
func (r Result[T]) Unwrap() (T, error) { return r.value, r.err }

// Exercise 9: Generic memoize
func Memoize[K comparable, V any](fn func(K) V) func(K) V {
	var mu sync.Mutex
	cache := make(map[K]V)
	return func(k K) V {
		mu.Lock()
		defer mu.Unlock()
		if v, ok := cache[k]; ok { return v }
		v := fn(k)
		cache[k] = v
		return v
	}
}

// Exercise 10: Future
type Future[T any] struct {
	result T
	err    error
	done   chan struct{}
}

func NewFuture[T any](fn func() (T, error)) *Future[T] {
	f := &Future[T]{done: make(chan struct{})}
	go func() {
		f.result, f.err = fn()
		close(f.done)
	}()
	return f
}

func (f *Future[T]) Result() (T, error) {
	<-f.done
	return f.result, f.err
}

// Exercise 8: Decorator pattern
type Logger interface{ Log(msg string) }
type BaseLogger struct{}
func (l *BaseLogger) Log(msg string) { fmt.Println(msg) }

type TimestampLogger struct{ inner Logger }
func (l *TimestampLogger) Log(msg string) {
	l.inner.Log(fmt.Sprintf("[%d] %s", 1704067200, msg))
}

type PrefixLogger struct{ inner Logger; prefix string }
func (l *PrefixLogger) Log(msg string) { l.inner.Log(l.prefix + msg) }

func main() {
	// Result
	r := Ok(42)
	v, _ := r.Unwrap()
	fmt.Println("Result:", v)

	// Memoize
	fib := Memoize(func(n int) int {
		if n <= 1 { return n }
		return n // simplified for demo
	})
	fmt.Println(fib(10), fib(10)) // computed once

	// Future
	f := NewFuture(func() (string, error) {
		return "hello from future", nil
	})
	result, _ := f.Result()
	fmt.Println(result)

	// Decorator
	var logger Logger = &BaseLogger{}
	logger = &PrefixLogger{inner: logger, prefix: "APP: "}
	logger = &TimestampLogger{inner: logger}
	logger.Log("service started")
}
