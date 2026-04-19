package main

import (
	"errors"
	"fmt"
	"os"
)

// Sentinel errors
var (
	ErrNotFound   = errors.New("not found")
	ErrPermission = errors.New("permission denied")
)

// Custom error type
type AppError struct {
	Code    int
	Message string
	Err     error
}

func (e *AppError) Error() string {
	return fmt.Sprintf("[%d] %s", e.Code, e.Message)
}

func (e *AppError) Unwrap() error { return e.Err }

func main() {
	// --- Pointers ---
	x := 42
	p := &x
	fmt.Printf("x=%d, &x=%p, *p=%d\n", x, p, *p)

	increment(p)
	fmt.Println("After increment:", x) // 43

	// --- Error handling ---
	if err := writeFile("/tmp/go_test.txt", "hello"); err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("File written")
	}

	// Error wrapping + inspection
	err := findUser(999)
	if errors.Is(err, ErrNotFound) {
		fmt.Println("User not found — show 404")
	}

	var appErr *AppError
	if errors.As(err, &appErr) {
		fmt.Printf("App error code: %d\n", appErr.Code)
	}

	// os.Args example
	fmt.Println("Program name:", os.Args[0])
}

func increment(p *int) {
	*p++
}

func writeFile(path, content string) error {
	err := os.WriteFile(path, []byte(content), 0644)
	if err != nil {
		return fmt.Errorf("writeFile %s: %w", path, err)
	}
	return nil
}

func findUser(id int) error {
	// Simulating DB miss
	return &AppError{
		Code:    404,
		Message: fmt.Sprintf("user %d not found", id),
		Err:     ErrNotFound,
	}
}
