package main

import (
	"errors"
	"fmt"
	"strings"
)

// Exercise 1
func removeDuplicates(s []int) []int {
	seen := make(map[int]bool)
	result := s[:0]
	for _, v := range s {
		if !seen[v] {
			seen[v] = true
			result = append(result, v)
		}
	}
	return result
}

// Exercise 2
func flatten(s [][]int) []int {
	var result []int
	for _, row := range s {
		result = append(result, row...)
	}
	return result
}

// Exercise 4
func wordCount(s string) map[string]int {
	counts := make(map[string]int)
	for _, w := range strings.Fields(s) {
		counts[strings.ToLower(w)]++
	}
	return counts
}

// Exercise 6
type BankAccount struct {
	owner   string
	balance float64
}

func (a *BankAccount) Deposit(amount float64) { a.balance += amount }

func (a *BankAccount) Withdraw(amount float64) error {
	if amount > a.balance {
		return errors.New("insufficient funds")
	}
	a.balance -= amount
	return nil
}

func (a *BankAccount) Balance() float64 { return a.balance }

// Exercise 9
type Storage interface {
	Save(key, value string) error
	Get(key string) (string, error)
}

type MemStorage struct{ data map[string]string }

func NewMemStorage() *MemStorage { return &MemStorage{data: make(map[string]string)} }

func (m *MemStorage) Save(k, v string) error {
	m.data[k] = v
	return nil
}

func (m *MemStorage) Get(k string) (string, error) {
	v, ok := m.data[k]
	if !ok { return "", fmt.Errorf("key %q not found", k) }
	return v, nil
}

// Exercise 10
type Logger interface{ Log(msg string) }

type ConsoleLogger struct{}
func (l ConsoleLogger) Log(msg string) { fmt.Println("[LOG]", msg) }

type SilentLogger struct{}
func (l SilentLogger) Log(msg string) {}

func doWork(l Logger) { l.Log("doing work") }

func main() {
	fmt.Println(removeDuplicates([]int{1, 2, 2, 3, 3, 3}))
	fmt.Println(flatten([][]int{{1, 2}, {3, 4}, {5}}))
	fmt.Println(wordCount("hello world hello go"))

	acc := &BankAccount{owner: "Alice", balance: 1000}
	acc.Deposit(500)
	fmt.Println(acc.Balance())
	if err := acc.Withdraw(2000); err != nil {
		fmt.Println(err)
	}

	store := NewMemStorage()
	store.Save("name", "Alice")
	v, _ := store.Get("name")
	fmt.Println(v)

	doWork(ConsoleLogger{})
	doWork(SilentLogger{})
}
