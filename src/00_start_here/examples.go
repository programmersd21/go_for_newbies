package main

import (
	"fmt"
	"runtime"
)

func main() {
	// Basic output
	fmt.Println("Hello, Go!")
	fmt.Printf("Go version: %s\n", runtime.Version())
	fmt.Printf("OS: %s, Arch: %s\n", runtime.GOOS, runtime.GOARCH)

	// Multiple return values (preview of Go's power)
	result, err := divide(10, 2)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Printf("10 / 2 = %.2f\n", result)

	// This is idiomatic Go error handling
	_, err = divide(10, 0)
	if err != nil {
		fmt.Println("Caught error:", err)
	}
}

func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("division by zero")
	}
	return a / b, nil
}
