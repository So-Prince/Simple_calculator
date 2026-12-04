# Simple Calculator

A small Go project containing arithmetic operations split across separate source files.

## Operations
The repository includes separate implementations for:
- Addition
- Subtraction
- Multiplication or percentage-related calculation (see source files)
- Division

## Technologies
- Go

## Requirements
- Go version declared in `go.mod`.

## Run
    go run .

If the source files define separate entry points or packages, run the intended program from the relevant directory.

## Build and test
    go build ./...
    go test ./...
    go vet ./...

## Suggested improvements
- Define and document the calculator's input contract.
- Handle division by zero.
- Add tests for positive, negative, decimal, and boundary values.
- Return errors for invalid operations.
- Provide a clear command-line interface.

## Author
Prince Ofuru Solomon — [GitHub](https://github.com/So-Prince)

*Foundational Go exercise.*