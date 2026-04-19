# Module 02 Exercises

## Packages
1. Create a package `mathutil` with exported functions: `Add`, `Subtract`, `Multiply`. Import and use from `main`.
2. Add an unexported helper `clamp(val, min, max int) int` inside `mathutil`.

## Errors
3. Create a `NotFoundError` struct with `ID` field. Make it implement the `error` interface.
4. Write a `findProduct(id int) (*Product, error)` that returns `NotFoundError` when id > 100.
5. Use `errors.Is` and `errors.As` to distinguish error types.
6. Write a function that wraps errors with 3 layers of context. Then unwrap and print each layer.

## Pointers
7. Write `swap(a, b *int)` that swaps two integers via pointers.
8. Write a function that takes `*[]int` and appends a value to the slice.
9. Create a struct `Counter` with a method `Increment()` using pointer receiver. Why must it be a pointer receiver?
10. Write a function that returns `*int` — return nil when input is negative, pointer to doubled value otherwise.
