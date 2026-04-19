package main

import (
	"errors"
	"fmt"
)

// --- Variables & Constants ---
const AppName = "GoApp"
const (
	RoleAdmin = iota
	RoleEditor
	RoleViewer
)

func main() {
	// Zero values
	var count int
	var name string
	var active bool
	fmt.Printf("Zeros: %d, %q, %v\n", count, name, active)

	// Short declaration
	score := 95
	greeting := "Hello, " + AppName
	fmt.Println(greeting, "| Score:", score)

	// iota roles
	fmt.Println("Roles:", RoleAdmin, RoleEditor, RoleViewer) // 0 1 2

	// Conditionals
	if score >= 90 {
		fmt.Println("Grade: A")
	} else if score >= 80 {
		fmt.Println("Grade: B")
	} else {
		fmt.Println("Grade: C")
	}

	// Switch
	switch RoleAdmin {
	case 0:
		fmt.Println("Admin user")
	case 1:
		fmt.Println("Editor user")
	default:
		fmt.Println("Viewer user")
	}

	// Loops
	total := 0
	for i := 1; i <= 5; i++ {
		total += i
	}
	fmt.Println("Sum 1-5:", total)

	// Range over string
	for i, ch := range "Go!" {
		fmt.Printf("  [%d] = %c\n", i, ch)
	}

	// Functions
	result, err := safeDivide(10, 3)
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Printf("10 / 3 = %.4f\n", result)
	}

	fmt.Println("Sum variadic:", sumAll(1, 2, 3, 4, 5))
}

func safeDivide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("division by zero")
	}
	return a / b, nil
}

func sumAll(nums ...int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}
