package main

import (
	"container/heap"
	"fmt"
)

// Coding Problem 1: Stack
type Stack[T any] struct{ items []T }
func (s *Stack[T]) Push(v T)      { s.items = append(s.items, v) }
func (s *Stack[T]) Pop() (T, bool) {
	var zero T
	if len(s.items) == 0 { return zero, false }
	v := s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	return v, true
}
func (s *Stack[T]) Peek() (T, bool) {
	var zero T
	if len(s.items) == 0 { return zero, false }
	return s.items[len(s.items)-1], true
}

// Coding Problem 3: Permutations
func permutations(s string) []string {
	if len(s) <= 1 { return []string{s} }
	var result []string
	for i, ch := range s {
		rest := s[:i] + s[i+1:]
		for _, p := range permutations(rest) {
			result = append(result, string(ch)+p)
		}
	}
	return result
}

// Coding Problem 4: Binary Search
func binarySearch(nums []int, target int) int {
	lo, hi := 0, len(nums)-1
	for lo <= hi {
		mid := lo + (hi-lo)/2
		if nums[mid] == target { return mid }
		if nums[mid] < target  { lo = mid + 1 } else { hi = mid - 1 }
	}
	return -1
}

// Coding Problem 6: Merge sorted slices
func mergeSorted(a, b []int) []int {
	result := make([]int, 0, len(a)+len(b))
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		if a[i] <= b[j] { result = append(result, a[i]); i++ } else { result = append(result, b[j]); j++ }
	}
	result = append(result, a[i:]...)
	result = append(result, b[j:]...)
	return result
}

// Coding Problem 9: Min Heap
type MinHeap []int
func (h MinHeap) Len() int           { return len(h) }
func (h MinHeap) Less(i, j int) bool { return h[i] < h[j] }
func (h MinHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *MinHeap) Push(x any)        { *h = append(*h, x.(int)) }
func (h *MinHeap) Pop() any {
	old := *h; n := len(old); x := old[n-1]; *h = old[:n-1]; return x
}

// Coding Problem 10: Generic Filter
func Filter[T any](s []T, fn func(T) bool) []T {
	var result []T
	for _, v := range s {
		if fn(v) { result = append(result, v) }
	}
	return result
}

func main() {
	// Stack
	s := Stack[int]{}
	s.Push(1); s.Push(2); s.Push(3)
	v, _ := s.Pop()
	fmt.Println("Stack pop:", v)

	// Permutations
	fmt.Println("Perms of abc:", permutations("abc"))

	// Binary search
	fmt.Println("BS:", binarySearch([]int{1, 3, 5, 7, 9, 11}, 7)) // 3

	// Merge
	fmt.Println("Merge:", mergeSorted([]int{1, 3, 5}, []int{2, 4, 6}))

	// Min Heap
	h := &MinHeap{5, 3, 1, 4, 2}
	heap.Init(h)
	fmt.Println("Min:", (*h)[0])

	// Filter
	evens := Filter([]int{1, 2, 3, 4, 5, 6}, func(n int) bool { return n%2 == 0 })
	fmt.Println("Evens:", evens)
}
