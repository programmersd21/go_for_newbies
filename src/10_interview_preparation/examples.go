package main

import (
	"fmt"
	"sort"
	"strings"
)

func main() {
	// Common interview problems solved idiomatically

	// 1. Two Sum
	fmt.Println(twoSum([]int{2, 7, 11, 15}, 9)) // [0 1]

	// 2. Valid Parentheses
	fmt.Println(isValid("()[]{}"))  // true
	fmt.Println(isValid("(]"))      // false

	// 3. Reverse linked list (using slice as demo)
	fmt.Println(reverseSlice([]int{1, 2, 3, 4, 5}))

	// 4. Anagram check
	fmt.Println(isAnagram("anagram", "nagaram")) // true

	// 5. LRU (see module 07)

	// 6. Concurrent safe counter
	// (see module 04)

	// 7. First non-repeating char
	fmt.Println(firstUnique("leetcode")) // l

	// 8. Group anagrams
	fmt.Println(groupAnagrams([]string{"eat", "tea", "tan", "ate", "nat", "bat"}))
}

func twoSum(nums []int, target int) []int {
	seen := make(map[int]int) // val → index
	for i, n := range nums {
		if j, ok := seen[target-n]; ok {
			return []int{j, i}
		}
		seen[n] = i
	}
	return nil
}

func isValid(s string) bool {
	stack := []rune{}
	pairs := map[rune]rune{')': '(', ']': '[', '}': '{'}
	for _, ch := range s {
		if ch == '(' || ch == '[' || ch == '{' {
			stack = append(stack, ch)
		} else {
			if len(stack) == 0 || stack[len(stack)-1] != pairs[ch] {
				return false
			}
			stack = stack[:len(stack)-1]
		}
	}
	return len(stack) == 0
}

func reverseSlice(s []int) []int {
	result := make([]int, len(s))
	copy(result, s)
	for i, j := 0, len(result)-1; i < j; i, j = i+1, j-1 {
		result[i], result[j] = result[j], result[i]
	}
	return result
}

func isAnagram(s, t string) bool {
	if len(s) != len(t) { return false }
	counts := [26]int{}
	for i := range s {
		counts[s[i]-'a']++
		counts[t[i]-'a']--
	}
	return counts == [26]int{}
}

func firstUnique(s string) byte {
	counts := [26]int{}
	for _, ch := range s { counts[ch-'a']++ }
	for _, ch := range s {
		if counts[ch-'a'] == 1 { return byte(ch) }
	}
	return 0
}

func groupAnagrams(strs []string) [][]string {
	groups := make(map[string][]string)
	for _, s := range strs {
		key := sortString(s)
		groups[key] = append(groups[key], s)
	}
	result := make([][]string, 0, len(groups))
	for _, g := range groups { result = append(result, g) }
	return result
}

func sortString(s string) string {
	r := []byte(s)
	sort.Slice(r, func(i, j int) bool { return r[i] < r[j] })
	return string(r)
}

// Idiomatic Go: check interface implementation at compile time
type Stringer interface{ String() string }
type MyType struct{ name string }
func (m MyType) String() string { return m.name }
var _ Stringer = MyType{} // compile-time check

// Common pitfall: loop variable capture (Go 1.22 fixed this)
func closurePitfall() {
	funcs := make([]func(), 3)
	for i := range funcs {
		i := i // pre-1.22 fix (no longer needed in 1.22+)
		funcs[i] = func() { fmt.Println(i) }
	}
	for _, f := range funcs { f() }
}

var _ = strings.Builder{} // ensure import used
