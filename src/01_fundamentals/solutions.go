package main

import "fmt"

func main() {
	fmt.Println(grade(95))   // A
	fizzbuzz(15)
	fmt.Println(isPrime(17)) // true
	fmt.Println(reverseString("hello")) // olleh
	min, max := minMax([]int{3, 1, 4, 1, 5, 9, 2, 6})
	fmt.Println(min, max)    // 1 9
	fmt.Println(average(1, 2, 3, 4, 5)) // 3.0
	fmt.Println(fibonacci(8)) // [0 1 1 2 3 5 8 13]
}

func grade(score int) string {
	switch {
	case score >= 90: return "A"
	case score >= 80: return "B"
	case score >= 70: return "C"
	case score >= 60: return "D"
	default:          return "F"
	}
}

func fizzbuzz(n int) {
	for i := 1; i <= n; i++ {
		switch {
		case i%15 == 0: fmt.Println("FizzBuzz")
		case i%3 == 0:  fmt.Println("Fizz")
		case i%5 == 0:  fmt.Println("Buzz")
		default:        fmt.Println(i)
		}
	}
}

func isPrime(n int) bool {
	if n < 2 { return false }
	for i := 2; i*i <= n; i++ {
		if n%i == 0 { return false }
	}
	return true
}

func reverseString(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

func minMax(nums []int) (int, int) {
	min, max := nums[0], nums[0]
	for _, v := range nums[1:] {
		if v < min { min = v }
		if v > max { max = v }
	}
	return min, max
}

func average(nums ...float64) float64 {
	if len(nums) == 0 { return 0 }
	sum := 0.0
	for _, n := range nums { sum += n }
	return sum / float64(len(nums))
}

func fibonacci(n int) []int {
	if n == 0 { return nil }
	fibs := make([]int, n)
	fibs[0] = 0
	if n > 1 { fibs[1] = 1 }
	for i := 2; i < n; i++ {
		fibs[i] = fibs[i-1] + fibs[i-2]
	}
	return fibs
}
