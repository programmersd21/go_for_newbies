# Module 05: Standard Library Mastery

## net/http

```go
// Server
http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
    fmt.Fprintln(w, "Hello!")
})
http.ListenAndServe(":8080", nil)

// Client
resp, err := http.Get("https://api.example.com/data")
defer resp.Body.Close()
body, _ := io.ReadAll(resp.Body)
```

**Custom client** (always use in production — default has no timeout!):
```go
client := &http.Client{Timeout: 10 * time.Second}
```

## encoding/json

```go
type User struct {
    ID    int    `json:"id"`
    Name  string `json:"name"`
    Email string `json:"email,omitempty"`
}

// Marshal (Go → JSON)
data, err := json.Marshal(user)

// Unmarshal (JSON → Go)
var u User
err := json.Unmarshal(data, &u)

// Stream encode/decode (preferred for HTTP)
json.NewEncoder(w).Encode(u)
json.NewDecoder(r.Body).Decode(&u)
```

## os & io

```go
// Files
data, err := os.ReadFile("file.txt")
err = os.WriteFile("out.txt", data, 0644)

f, err := os.Open("file.txt")
defer f.Close()

// Env vars
port := os.Getenv("PORT")
os.Setenv("KEY", "value")

// io utilities
reader := strings.NewReader("hello")
buf := new(bytes.Buffer)
io.Copy(buf, reader)
```

## time

```go
now := time.Now()
t := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)

// Duration
d := 5 * time.Second
time.Sleep(d)
timer := time.NewTimer(d)
ticker := time.NewTicker(1 * time.Second)
defer ticker.Stop()

// Formatting (Go uses reference time: Mon Jan 2 15:04:05 MST 2006)
now.Format("2006-01-02T15:04:05Z07:00")  // RFC3339
time.Parse("2006-01-02", "2026-01-15")
```

## context

Context is the idiomatic way to propagate:
1. **Cancellation**: stop work when no longer needed
2. **Deadline/Timeout**: stop work after N time
3. **Values**: request-scoped data (auth, trace ID)

```go
// Hierarchy
ctx := context.Background()           // root
ctx, cancel := context.WithCancel(ctx)
ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
ctx, cancel := context.WithDeadline(ctx, time.Now().Add(5*time.Second))
ctx = context.WithValue(ctx, key, value)  // key must be unexported type!

// Check cancellation
select {
case <-ctx.Done():
    return ctx.Err()  // context.Canceled or context.DeadlineExceeded
default:
}

// Always pass ctx as first arg
func fetchData(ctx context.Context, url string) ([]byte, error) {
    req, _ := http.NewRequestWithContext(ctx, "GET", url, nil)
    resp, err := http.DefaultClient.Do(req)
    ...
}
```

**Context values**: use typed keys, never strings:
```go
type contextKey string
const requestIDKey contextKey = "requestID"

ctx = context.WithValue(ctx, requestIDKey, "abc-123")
id := ctx.Value(requestIDKey).(string)
```
