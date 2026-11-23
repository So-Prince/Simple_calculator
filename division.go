package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("math error: division by zero")
	}
	return a / b, nil
}

func main() {
	reader := bufio.NewReader(os.Stdin)

	// Read first number
	fmt.Print("Enter first number: ")
	inputA, _ := reader.ReadString('\n')
	inputA = strings.TrimSpace(inputA)

	a, err := strconv.ParseFloat(inputA, 64)
	if err != nil {
		fmt.Println("Input error: first value is not a valid number")
		return
	}

	// Read second number
	fmt.Print("Enter second number: ")
	inputB, _ := reader.ReadString('\n')
	inputB = strings.TrimSpace(inputB)

	b, err := strconv.ParseFloat(inputB, 64)
	if err != nil {
		fmt.Println("Input error: second value is not a valid number")
		return
	}

	// Perform division
	result, err := divide(a, b)
	if err != nil {
		fmt.Println("Calculation error:", err)
		return
	}

	fmt.Printf("Result: %.4f\n", result)
}
