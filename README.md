# Simple Calculator

A command-line calculator and reusable Go arithmetic package. It supports addition, subtraction, multiplication, division, and percentage calculations using floating-point operands.

## Features

- Add one or more numbers.
- Subtract, multiply, or divide two numbers.
- Calculate a percentage of a base value.
- Validate operand counts and reject invalid/non-finite numbers.
- Return a specific error for division by zero.
- Detect arithmetic overflow.
- Includes unit tests and GitHub Actions CI.

## Requirements

- Go 1.22 or later.
- No third-party dependencies.

## Run

```bash
go run . add 1.5 2.5 3
go run . sub 10 4
go run . mul 6 7
go run . div 22 7
go run . percent 15 200
```

Example output:

```text
Result: 7
```

For percentage, the first operand is the percentage and the second is the base. For example, `percent 15 200` calculates 15% of 200 and returns 30.

## Use as a Go package

The arithmetic functions are in the root `main` package for this small CLI exercise. They can be moved into a dedicated library package if the project grows into a reusable module.

## Development checks

```bash
gofmt -w .
go vet ./...
go test -race ./...
go build ./...
```

Tests cover normal arithmetic, decimals, negative values, percentage calculations, invalid operands, overflow, division by zero, and CLI validation.

## Project structure

```text
.
├── main.go
├── calculator.go
├── calculator_test.go
├── go.mod
└── README.md
```

## Author

Prince Ofuru Solomon — [GitHub](https://github.com/So-Prince)
