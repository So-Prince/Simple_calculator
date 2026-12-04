package main

import (
	"errors"
	"fmt"
	"math"
)

var ErrDivisionByZero = errors.New("division by zero")

func Add(numbers ...float64) (float64, error) {
	if len(numbers) == 0 {
		return 0, errors.New("addition requires at least one number")
	}
	total := 0.0
	for _, number := range numbers {
		if !isFinite(number) {
			return 0, errors.New("all operands must be finite numbers")
		}
		total += number
		if !isFinite(total) {
			return 0, errors.New("addition result is outside the supported numeric range")
		}
	}
	return total, nil
}

func Subtract(a, b float64) (float64, error) {
	if err := validateOperands(a, b); err != nil {
		return 0, err
	}
	result := a - b
	if !isFinite(result) {
		return 0, errors.New("subtraction result is outside the supported numeric range")
	}
	return result, nil
}

func Multiply(a, b float64) (float64, error) {
	if err := validateOperands(a, b); err != nil {
		return 0, err
	}
	result := a * b
	if !isFinite(result) {
		return 0, errors.New("multiplication result is outside the supported numeric range")
	}
	return result, nil
}

func Divide(a, b float64) (float64, error) {
	if err := validateOperands(a, b); err != nil {
		return 0, err
	}
	if b == 0 {
		return 0, ErrDivisionByZero
	}
	result := a / b
	if !isFinite(result) {
		return 0, errors.New("division result is outside the supported numeric range")
	}
	return result, nil
}

// Percentage returns percent percent of base, e.g. Percentage(15, 200) = 30.
func Percentage(percent, base float64) (float64, error) {
	if err := validateOperands(percent, base); err != nil {
		return 0, err
	}
	result := (percent / 100) * base
	if !isFinite(result) {
		return 0, errors.New("percentage result is outside the supported numeric range")
	}
	return result, nil
}

func Calculate(operation string, numbers []float64) (float64, error) {
	switch operation {
	case "add", "addition", "+":
		return Add(numbers...)
	case "sub", "subtract", "subtraction", "-":
		if err := requireCount(operation, numbers, 2); err != nil {
			return 0, err
		}
		return Subtract(numbers[0], numbers[1])
	case "mul", "multiply", "multiplication", "*":
		if err := requireCount(operation, numbers, 2); err != nil {
			return 0, err
		}
		return Multiply(numbers[0], numbers[1])
	case "div", "divide", "division", "/":
		if err := requireCount(operation, numbers, 2); err != nil {
			return 0, err
		}
		return Divide(numbers[0], numbers[1])
	case "percent", "percentage":
		if err := requireCount(operation, numbers, 2); err != nil {
			return 0, err
		}
		return Percentage(numbers[0], numbers[1])
	default:
		return 0, fmt.Errorf("unsupported operation %q", operation)
	}
}

func requireCount(operation string, numbers []float64, expected int) error {
	if len(numbers) != expected {
		return fmt.Errorf("%s requires exactly %d operands", operation, expected)
	}
	return nil
}

func validateOperands(numbers ...float64) error {
	for _, number := range numbers {
		if !isFinite(number) {
			return errors.New("all operands must be finite numbers")
		}
	}
	return nil
}

func isFinite(number float64) bool {
	return !math.IsNaN(number) && !math.IsInf(number, 0)
}
