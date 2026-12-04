package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(args []string, output io.Writer) error {
	if len(args) < 2 {
		return errors.New("usage: go run . <add|sub|mul|div|percent> <number> [number ...]")
	}

	numbers := make([]float64, 0, len(args)-1)
	for _, argument := range args[1:] {
		number, err := strconv.ParseFloat(argument, 64)
		if err != nil {
			return fmt.Errorf("invalid number %q", argument)
		}
		numbers = append(numbers, number)
	}

	result, err := Calculate(args[0], numbers)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(output, "Result: %.10g\n", result)
	return err
}
