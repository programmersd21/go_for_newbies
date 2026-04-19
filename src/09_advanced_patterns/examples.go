package main

import (
	"bytes"
	"context"
	"fmt"
	"sync"
	"time"
)

// --- Functional Options ---
type ServerConfig struct {
	addr    string
	timeout time.Duration
	maxConn int
}

type Option func(*ServerConfig)

func WithAddr(addr string) Option        { return func(s *ServerConfig) { s.addr = addr } }
func WithTimeout(d time.Duration) Option { return func(s *ServerConfig) { s.timeout = d } }
func WithMaxConn(n int) Option           { return func(s *ServerConfig) { s.maxConn = n } }

func NewServerConfig(opts ...Option) *ServerConfig {
	cfg := &ServerConfig{addr: ":8080", timeout: 30 * time.Second, maxConn: 100}
	for _, opt := range opts { opt(cfg) }
	return cfg
}

// --- Clean Architecture ---
type Product struct {
	ID    int
	Name  string
	Price float64
}

type ProductRepository interface {
	Save(ctx context.Context, p *Product) error
	FindByID(ctx context.Context, id int) (*Product, error)
	FindAll(ctx context.Context) ([]*Product, error)
}

type ProductService struct {
	repo ProductRepository
}

func (s *ProductService) Create(ctx context.Context, name string, price float64) (*Product, error) {
	if name == "" { return nil, fmt.Errorf("name is required") }
	if price < 0  { return nil, fmt.Errorf("price must be positive") }
	p := &Product{Name: name, Price: price}
	return p, s.repo.Save(ctx, p)
}

// Memory repo (for tests / examples)
type MemProductRepo struct {
	mu     sync.Mutex
	items  map[int]*Product
	nextID int
}

func NewMemProductRepo() *MemProductRepo {
	return &MemProductRepo{items: make(map[int]*Product), nextID: 1}
}

func (r *MemProductRepo) Save(ctx context.Context, p *Product) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	p.ID = r.nextID; r.nextID++
	r.items[p.ID] = p
	return nil
}

func (r *MemProductRepo) FindByID(ctx context.Context, id int) (*Product, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	p, ok := r.items[id]
	if !ok { return nil, fmt.Errorf("product %d not found", id) }
	return p, nil
}

func (r *MemProductRepo) FindAll(ctx context.Context) ([]*Product, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	items := make([]*Product, 0, len(r.items))
	for _, p := range r.items { items = append(items, p) }
	return items, nil
}

// --- sync.Pool ---
var bufPool = sync.Pool{New: func() any { return new(bytes.Buffer) }}

func renderJSON(data string) string {
	buf := bufPool.Get().(*bytes.Buffer)
	buf.Reset()
	defer bufPool.Put(buf)
	fmt.Fprintf(buf, `{"data":"%s"}`, data)
	return buf.String()
}

func main() {
	// Functional options
	cfg := NewServerConfig(WithAddr(":9090"), WithTimeout(10*time.Second))
	fmt.Printf("Server: addr=%s timeout=%v\n", cfg.addr, cfg.timeout)

	// Clean architecture
	repo := NewMemProductRepo()
	svc := &ProductService{repo: repo}
	ctx := context.Background()

	p, _ := svc.Create(ctx, "Widget", 9.99)
	fmt.Printf("Created: %+v\n", p)

	found, _ := repo.FindByID(ctx, 1)
	fmt.Printf("Found: %+v\n", found)

	// Pool
	for i := 0; i < 3; i++ {
		fmt.Println(renderJSON(fmt.Sprintf("item%d", i)))
	}
}
