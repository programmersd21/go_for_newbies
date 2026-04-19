package main

import (
	"errors"
	"fmt"
)

// Exercise 3
type NotFoundError struct {
	ID int
}
func (e *NotFoundError) Error() string {
	return fmt.Sprintf("item with id %d not found", e.ID)
}

type Product struct {
	ID   int
	Name string
}

// Exercise 4
func findProduct(id int) (*Product, error) {
	if id > 100 {
		return nil, &NotFoundError{ID: id}
	}
	return &Product{ID: id, Name: fmt.Sprintf("Product-%d", id)}, nil
}

// Exercise 7
func swap(a, b *int) {
	*a, *b = *b, *a
}

// Exercise 8
func appendToSlice(s *[]int, val int) {
	*s = append(*s, val)
}

// Exercise 9
type Counter struct{ count int }
func (c *Counter) Increment() { c.count++ }  // pointer receiver: mutates struct
func (c Counter) Value() int  { return c.count }

// Exercise 10
func doubleIfPositive(n int) *int {
	if n < 0 { return nil }
	result := n * 2
	return &result
}

func main() {
	// Exercise 5
	_, err := findProduct(200)
	var nfe *NotFoundError
	if errors.As(err, &nfe) {
		fmt.Println("Not found ID:", nfe.ID)
	}

	// Exercise 7
	a, b := 5, 10
	swap(&a, &b)
	fmt.Println(a, b) // 10 5

	// Exercise 8
	s := []int{1, 2, 3}
	appendToSlice(&s, 4)
	fmt.Println(s) // [1 2 3 4]

	// Exercise 9
	c := Counter{}
	c.Increment()
	c.Increment()
	fmt.Println(c.Value()) // 2

	// Exercise 10
	fmt.Println(doubleIfPositive(5))   // &10
	fmt.Println(doubleIfPositive(-1))  // <nil>
}
