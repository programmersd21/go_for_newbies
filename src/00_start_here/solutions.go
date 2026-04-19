package main

import (
	"fmt"
	"runtime"
)

func main() {
	// Exercise 3: Print name and OS
	fmt.Printf("Name: Alex | OS: %s\n", runtime.GOOS)

	// Exercise 4: divide with remainder
	quotient, remainder, err := divideWithRemainder(10, 3)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Printf("10 / 3 = %d remainder %d\n", quotient, remainder)
}

// Exercise 4 solution
func divideWithRemainder(a, b int) (int, int, error) {
	if b == 0 {
		return 0, 0, fmt.Errorf("division by zero")
	}
	return a / b, a % b, nil
}
