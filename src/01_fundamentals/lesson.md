# Module 01: Fundamentals

## Variables

Go has two ways to declare variables:

```go
var x int = 10      // explicit type
y := 20             // short declaration (inferred type)
```

**Why two ways?** `var` is required at package level; `:=` is shorthand inside functions.

### Zero Values
Every type has a default zero value — Go never has uninitialized memory:
| Type | Zero Value |
|------|-----------|
| int | 0 |
| float64 | 0.0 |
| string | "" |
| bool | false |
| pointer | nil |

## Constants

```go
const Pi = 3.14159
const (
    StatusOK    = 200
    StatusNotFound = 404
)
```

**iota** — auto-incrementing constant:
```go
const (
    Small = iota // 0
    Medium       // 1
    Large        // 2
)
```

## Types

**Basic types**: `int`, `int8/16/32/64`, `uint`, `float32/64`, `bool`, `string`, `byte`, `rune`

**Rule**: Always use `int` unless you have a specific reason (e.g., bit-packing, C interop).

## Conditionals

```go
if x > 10 {
    fmt.Println("big")
} else if x == 10 {
    fmt.Println("ten")
} else {
    fmt.Println("small")
}

// Init statement (idiomatic Go)
if err := doSomething(); err != nil {
    return err
}
```

## Switch

```go
switch status {
case 200:
    fmt.Println("OK")
case 404:
    fmt.Println("Not Found")
default:
    fmt.Println("Unknown")
}

// No condition = cleaner if-else
switch {
case x < 0:
    fmt.Println("negative")
case x == 0:
    fmt.Println("zero")
default:
    fmt.Println("positive")
}
```

## Loops

**Go has ONE loop: `for`**

```go
// Classic
for i := 0; i < 5; i++ { }

// While-style
for condition { }

// Infinite
for { }

// Range (slices, maps, strings, channels)
for i, v := range slice { }
for k, v := range m { }
for i, ch := range "hello" { }
```

## Functions

```go
// Basic
func add(a, b int) int { return a + b }

// Multiple returns (idiomatic)
func divide(a, b float64) (float64, error) {
    if b == 0 { return 0, errors.New("div by zero") }
    return a / b, nil
}

// Named returns (use sparingly)
func minMax(arr []int) (min, max int) {
    min, max = arr[0], arr[0]
    for _, v := range arr {
        if v < min { min = v }
        if v > max { max = v }
    }
    return
}

// Variadic
func sum(nums ...int) int {
    total := 0
    for _, n := range nums { total += n }
    return total
}
```

## Common Mistakes

1. `:=` outside function → use `var`
2. Unused variables → compile error in Go (intentional!)
3. Unused imports → compile error
4. Integer overflow: `int8` max is 127
5. String is immutable; use `[]byte` or `strings.Builder` for mutation
