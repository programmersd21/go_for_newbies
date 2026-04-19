package main

import (
	"container/list"
	"fmt"
	"sync"
	"time"
)

// Exercise 5: LRU Cache
type LRUCache struct {
	capacity int
	mu       sync.Mutex
	list     *list.List
	items    map[string]*list.Element
}

type lruEntry struct {
	key string
	val any
}

func NewLRU(cap int) *LRUCache {
	return &LRUCache{capacity: cap, list: list.New(), items: make(map[string]*list.Element)}
}

func (c *LRUCache) Get(key string) (any, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if el, ok := c.items[key]; ok {
		c.list.MoveToFront(el)
		return el.Value.(*lruEntry).val, true
	}
	return nil, false
}

func (c *LRUCache) Set(key string, val any) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if el, ok := c.items[key]; ok {
		c.list.MoveToFront(el)
		el.Value.(*lruEntry).val = val
		return
	}
	if c.list.Len() >= c.capacity {
		el := c.list.Back()
		c.list.Remove(el)
		delete(c.items, el.Value.(*lruEntry).key)
	}
	el := c.list.PushFront(&lruEntry{key, val})
	c.items[key] = el
}

// Exercise 4: Token Bucket Rate Limiter
type RateLimiter struct {
	tokens   float64
	capacity float64
	rate     float64
	mu       sync.Mutex
	lastTime time.Time
}

func NewRateLimiter(capacity, ratePerSec float64) *RateLimiter {
	return &RateLimiter{tokens: capacity, capacity: capacity, rate: ratePerSec, lastTime: time.Now()}
}

func (r *RateLimiter) Allow() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	now := time.Now()
	elapsed := now.Sub(r.lastTime).Seconds()
	r.tokens = min(r.capacity, r.tokens+elapsed*r.rate)
	r.lastTime = now
	if r.tokens >= 1 {
		r.tokens--
		return true
	}
	return false
}

func min(a, b float64) float64 {
	if a < b { return a }
	return b
}

func main() {
	// LRU
	lru := NewLRU(3)
	lru.Set("a", 1); lru.Set("b", 2); lru.Set("c", 3)
	lru.Get("a")          // a is now most recent
	lru.Set("d", 4)       // evicts b (least recently used)
	_, ok := lru.Get("b")
	fmt.Println("b exists:", ok) // false

	// Rate limiter
	rl := NewRateLimiter(5, 2) // 5 capacity, 2/sec
	for i := 0; i < 7; i++ {
		fmt.Printf("request %d: allowed=%v\n", i+1, rl.Allow())
	}
}
