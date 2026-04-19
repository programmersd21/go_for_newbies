# Module 03: Structs & Interfaces

## Arrays vs Slices

**Array**: fixed size, value type (copied on assignment)
```go
var arr [5]int             // [0 0 0 0 0]
arr2 := [3]string{"a","b","c"}
```

**Slice**: dynamic, reference type (points to underlying array)
```go
s := []int{1, 2, 3}
s = append(s, 4)           // may allocate new array
sub := s[1:3]              // [2 3] — shares memory!
```

**Internals**: a slice is `{pointer, length, capacity}`.
```go
s := make([]int, 3, 6)    // len=3, cap=6
fmt.Println(len(s), cap(s))
```

**Gotcha**: modifying a sub-slice modifies the original!
```go
a := []int{1, 2, 3, 4}
b := a[1:3]   // [2 3]
b[0] = 99
fmt.Println(a) // [1 99 3 4] ← a is changed!
```
Use `copy()` or `append` with 3-index slice to avoid this.

## Maps

```go
m := map[string]int{"alice": 90, "bob": 85}
m["carol"] = 78

val, ok := m["alice"]   // always use two-value form
if !ok { /* key missing */ }

delete(m, "bob")
```

**Never read from nil map** — it panics on write. Use `make(map[k]v)`.

## Structs

```go
type User struct {
    ID       int
    Name     string
    Email    string
    IsAdmin  bool
}

u := User{ID: 1, Name: "Alice", Email: "a@example.com"}
u.IsAdmin = true
```

**Embedding** (composition over inheritance):
```go
type Animal struct { Name string }
func (a Animal) Speak() string { return a.Name + " speaks" }

type Dog struct {
    Animal         // embedded — Dog gets Speak()
    Breed string
}
d := Dog{Animal: Animal{Name: "Rex"}, Breed: "Husky"}
fmt.Println(d.Speak()) // "Rex speaks"
```

## Methods

```go
// Value receiver — for read-only
func (u User) DisplayName() string { return u.Name }

// Pointer receiver — for mutation or large structs
func (u *User) Promote() { u.IsAdmin = true }
```

**Rule**: If any method has a pointer receiver, all methods should use pointer receivers.

## Interfaces

An interface defines **behavior** (a set of methods). Any type that implements all methods satisfies the interface — **implicitly**.

```go
type Writer interface {
    Write(data []byte) (int, error)
}

type FileWriter struct { path string }
func (f FileWriter) Write(data []byte) (int, error) { ... }

type NetworkWriter struct { addr string }
func (n NetworkWriter) Write(data []byte) (int, error) { ... }

// Both satisfy Writer — polymorphism!
func save(w Writer, data []byte) { w.Write(data) }
```

**Why interfaces matter for backend systems:**
- Swap implementations without changing callers (e.g., real DB ↔ mock DB in tests)
- Decouple layers: HTTP handler doesn't know if it's talking to Postgres or Redis
- Compose behaviors: `io.ReadWriter = io.Reader + io.Writer`

**Empty interface**: `any` (alias for `interface{}`) — accepts any type:
```go
func log(v any) { fmt.Println(v) }
```

**Type assertion**:
```go
var v any = "hello"
s, ok := v.(string)    // safe assertion
if ok { fmt.Println(s) }
```

**Type switch**:
```go
switch x := v.(type) {
case string:  fmt.Println("string:", x)
case int:     fmt.Println("int:", x)
default:      fmt.Println("unknown")
}
```
