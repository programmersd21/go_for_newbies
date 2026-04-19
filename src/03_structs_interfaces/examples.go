package main

import (
	"fmt"
	"math"
)

// --- Interfaces: Shape system ---
type Shape interface {
	Area() float64
	Perimeter() float64
}

type Circle struct{ Radius float64 }
type Rectangle struct{ Width, Height float64 }

func (c Circle) Area() float64      { return math.Pi * c.Radius * c.Radius }
func (c Circle) Perimeter() float64 { return 2 * math.Pi * c.Radius }
func (r Rectangle) Area() float64      { return r.Width * r.Height }
func (r Rectangle) Perimeter() float64 { return 2 * (r.Width + r.Height) }

func printShape(s Shape) {
	fmt.Printf("Area: %.2f | Perimeter: %.2f\n", s.Area(), s.Perimeter())
}

// --- Structs + Embedding ---
type Person struct {
	Name string
	Age  int
}

func (p Person) Greet() string {
	return fmt.Sprintf("Hi, I'm %s, age %d", p.Name, p.Age)
}

type Employee struct {
	Person
	Department string
	Salary     float64
}

func (e *Employee) Raise(pct float64) {
	e.Salary *= (1 + pct/100)
}

func main() {
	// Shapes via interface
	shapes := []Shape{
		Circle{Radius: 5},
		Rectangle{Width: 4, Height: 6},
	}
	for _, s := range shapes {
		printShape(s)
	}

	// Slice operations
	nums := make([]int, 0, 5)
	for i := 1; i <= 5; i++ {
		nums = append(nums, i*i)
	}
	fmt.Println("Squares:", nums)

	// Map
	scores := map[string]int{}
	for _, name := range []string{"Alice", "Bob", "Carol"} {
		scores[name] = len(name) * 10
	}
	for k, v := range scores {
		fmt.Printf("  %s: %d\n", k, v)
	}

	// Struct embedding
	emp := Employee{
		Person:     Person{Name: "Alice", Age: 30},
		Department: "Engineering",
		Salary:     100000,
	}
	fmt.Println(emp.Greet()) // promoted from Person
	emp.Raise(10)
	fmt.Printf("New salary: %.0f\n", emp.Salary)

	// Type switch
	values := []any{42, "hello", 3.14, true}
	for _, v := range values {
		switch x := v.(type) {
		case int:     fmt.Printf("int: %d\n", x)
		case string:  fmt.Printf("string: %s\n", x)
		case float64: fmt.Printf("float: %.2f\n", x)
		default:      fmt.Printf("other: %v\n", x)
		}
	}
}
