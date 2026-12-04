package main

import (
	"bytes"
	"math"
	"strings"
	"testing"
)

func TestArithmeticOperations(t *testing.T) {
	tests := []struct {
		name string
		run  func() (float64, error)
		want float64
	}{
		{name: "addition", run: func() (float64, error) { return Add(1.5, 2.5, 3) }, want: 7},
		{name: "subtraction", run: func() (float64, error) { return Subtract(9, 4) }, want: 5},
		{name: "multiplication", run: func() (float64, error) { return Multiply(-3, 4) }, want: -12},
		{name: "division", run: func() (float64, error) { return Divide(7, 2) }, want: 3.5},
		{name: "percentage", run: func() (float64, error) { return Percentage(15, 200) }, want: 30},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := test.run()
			if err != nil {
				t.Fatalf("operation returned error: %v", err)
			}
			if math.Abs(got-test.want) > 1e-9 {
				t.Fatalf("result = %v, want %v", got, test.want)
			}
		})
	}
}

func TestDivisionByZero(t *testing.T) {
	if _, err := Divide(10, 0); err != ErrDivisionByZero {
		t.Fatalf("Divide() error = %v, want %v", err, ErrDivisionByZero)
	}
}

func TestOperationsRejectInvalidInputs(t *testing.T) {
	if _, err := Add(); err == nil {
		t.Fatal("Add() should require at least one operand")
	}
	if _, err := Subtract(math.NaN(), 1); err == nil {
		t.Fatal("Subtract() should reject NaN")
	}
	if _, err := Multiply(math.MaxFloat64, 2); err == nil {
		t.Fatal("Multiply() should reject overflow")
	}
	if _, err := Percentage(math.Inf(1), 10); err == nil {
		t.Fatal("Percentage() should reject infinite operands")
	}
}

func TestCalculateOperationsAndArity(t *testing.T) {
	result, err := Calculate("add", []float64{1, 2, 3})
	if err != nil || result != 6 {
		t.Fatalf("Calculate(add) = %v, %v; want 6, nil", result, err)
	}
	if _, err := Calculate("divide", []float64{4}); err == nil {
		t.Fatal("division should require two operands")
	}
	if _, err := Calculate("unknown", []float64{1, 2}); err == nil {
		t.Fatal("unknown operation should return an error")
	}
}

func TestRun(t *testing.T) {
	var output bytes.Buffer
	if err := run([]string{"add", "1.5", "2.5"}, &output); err != nil {
		t.Fatal(err)
	}
	if output.String() != "Result: 4\n" {
		t.Fatalf("output = %q", output.String())
	}

	output.Reset()
	if err := run([]string{"percent", "15", "200"}, &output); err != nil {
		t.Fatal(err)
	}
	if output.String() != "Result: 30\n" {
		t.Fatalf("output = %q", output.String())
	}
}

func TestRunRejectsInvalidArguments(t *testing.T) {
	var output strings.Builder
	tests := [][]string{
		nil,
		{"add"},
		{"divide", "4", "0"},
		{"subtract", "not-a-number", "2"},
		{"multiply", "2"},
	}
	for _, args := range tests {
		if err := run(args, &output); err == nil {
			t.Errorf("run(%v) expected an error", args)
		}
	}
}
