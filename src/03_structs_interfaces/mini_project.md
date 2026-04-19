# Mini Project: Shape Calculator

## Goal
A CLI tool to compute area and perimeter of shapes using interfaces.

## Features
- Supports circle, rectangle, triangle
- `Shape` interface with `Area()` and `Perimeter()`
- Reads shape type and dimensions from args

## Usage
```bash
go run . circle 5
go run . rectangle 4 6
go run . triangle 3 4 5
```

## Architecture
```
shapes/
├── main.go
├── shapes/
│   ├── circle.go
│   ├── rectangle.go
│   └── triangle.go
└── shapes/interface.go
```

## Steps
1. Define `Shape` interface
2. Implement each shape
3. Parse args in main
4. Select shape with switch
5. Print area + perimeter
