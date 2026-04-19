# Module 03 Exercises

## Slices
1. Write `removeDuplicates(s []int) []int` using a map.
2. Write `flatten(s [][]int) []int`.
3. Explain what happens when you append beyond capacity. What does Go do?

## Maps
4. Write `wordCount(s string) map[string]int`.
5. Write `invertMap(m map[string]int) map[int]string`.

## Structs
6. Create a `BankAccount` struct with `Deposit`, `Withdraw` (error if insufficient), `Balance` methods.
7. Embed `Address` into `User`. Add a method `FullAddress() string`.

## Interfaces
8. Define `Stringer` interface (like `fmt.Stringer`). Implement it for `User` and `Product`.
9. Create a `Storage` interface with `Save(key, value string) error` and `Get(key string) (string, error)`. Implement with an in-memory map backend.
10. Create a `Logger` interface. Implement `ConsoleLogger` and `SilentLogger`. Write a function that takes `Logger`.
