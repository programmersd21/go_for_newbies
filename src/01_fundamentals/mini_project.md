# Mini Project: CLI Calculator

## Goal
A command-line calculator that evaluates expressions.

## Features
- Add, subtract, multiply, divide
- Handle division by zero
- Multiple operands: `calc 1 + 2 + 3`

## Architecture
```
calc/
├── main.go      ← entry point, arg parsing
└── math.go      ← pure math functions
```

## Steps
1. Parse `os.Args[1:]`
2. Extract numbers and operator
3. Apply operation
4. Print result with error handling

## Sample
```bash
$ go run . 10 / 3
Result: 3.333333
$ go run . 5 + 3
Result: 8
```

## Bonus
- Support chained operations: `10 + 5 - 2`
- Add `--precision` flag for decimal places
