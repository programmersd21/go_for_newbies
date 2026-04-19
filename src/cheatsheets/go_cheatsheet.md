# Go Cheatsheet 2026

## Variables
```go
var x int = 10        // explicit
y := 20               // inferred (functions only)
const Pi = 3.14
```

## Types
```
int int8 int16 int32 int64
uint float32 float64
bool string byte rune
```

## Control Flow
```go
if x > 0 { }
for i := 0; i < n; i++ { }
for condition { }
for { }  // infinite
for i, v := range slice { }
switch x { case 1: case 2: default: }
```

## Functions
```go
func f(a, b int) (int, error) { }
func f(nums ...int) int { }      // variadic
x := func(n int) int { return n } // anonymous
```

## Slices
```go
s := []int{1,2,3}
s = append(s, 4)
sub := s[1:3]
copy(dst, src)
make([]int, len, cap)
```

## Maps
```go
m := map[string]int{}
m["key"] = val
v, ok := m["key"]
delete(m, "key")
```

## Structs
```go
type T struct { Field Type }
t := T{Field: val}
t.Field
func (t *T) Method() {}
```

## Interfaces
```go
type I interface { Method() }
// implicit: any type with Method() satisfies I
var i I = &MyType{}
v, ok := i.(*MyType)  // type assertion
```

## Goroutines & Channels
```go
go func() { }()
ch := make(chan int)       // unbuffered
ch := make(chan int, 10)   // buffered
ch <- val                  // send
v := <-ch                  // receive
close(ch)
for v := range ch { }

select {
case v := <-ch1:
case ch2 <- val:
default:
}
```

## Errors
```go
errors.New("msg")
fmt.Errorf("ctx: %w", err)
errors.Is(err, target)
errors.As(err, &target)
```

## Sync
```go
var mu sync.Mutex
mu.Lock(); defer mu.Unlock()

var wg sync.WaitGroup
wg.Add(1); wg.Done(); wg.Wait()

var once sync.Once
once.Do(func() { })
```

## Context
```go
ctx := context.Background()
ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
defer cancel()
ctx, cancel = context.WithCancel(ctx)
<-ctx.Done()   // cancelled
ctx.Err()      // reason
```

## HTTP
```go
mux := http.NewServeMux()
mux.HandleFunc("GET /path", handler)
mux.HandleFunc("GET /path/{id}", handler)
r.PathValue("id")
http.ListenAndServe(":8080", mux)
```

## JSON
```go
json.Marshal(v)
json.Unmarshal(data, &v)
json.NewEncoder(w).Encode(v)
json.NewDecoder(r.Body).Decode(&v)
// Tags: `json:"name,omitempty"`
```

## Testing
```go
func TestAdd(t *testing.T) {
    got := Add(1, 2)
    if got != 3 { t.Errorf("got %d want %d", got, 3) }
}
// go test ./...
// go test -race ./...
// go test -cover ./...
```
