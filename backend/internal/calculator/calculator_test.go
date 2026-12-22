package calculator

import (
	"math"
	"testing"
)

func TestCalculate(t *testing.T) {
	tests := []struct {
		name      string
		operation string
		operands  []float64
		want      float64
	}{
		{"addition with a negative", "add", []float64{-2.5, 6}, 3.5},
		{"subtraction order", "subtract", []float64{2, 9}, -7},
		{"decimal multiplication", "multiply", []float64{0.25, 6}, 1.5},
		{"division order", "divide", []float64{9, -4}, -2.25},
		{"zero numerator", "divide", []float64{0, 4}, 0},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := Calculate(test.operation, test.operands)
			if err != nil || got != test.want {
				t.Fatalf("Calculate() = %v, %v; want %v, nil", got, err, test.want)
			}
		})
	}
}

func TestCalculateRejectsInvalidOperations(t *testing.T) {
	tests := []struct {
		name      string
		operation string
		operands  []float64
	}{
		{"unknown operation", "cube", []float64{1, 2}},
		{"missing operand", "add", []float64{1}},
		{"extra operand", "add", []float64{1, 2, 3}},
		{"division by zero", "divide", []float64{3, 0}},
		{"division by negative zero", "divide", []float64{3, math.Copysign(0, -1)}},
		{"infinite operand", "add", []float64{math.Inf(1), 0}},
		{"NaN operand", "add", []float64{2, math.NaN()}},
		{"result overflow", "multiply", []float64{math.MaxFloat64, 2}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if result, err := Calculate(test.operation, test.operands); err == nil {
				t.Fatalf("Calculate() = %v, nil; want an error", result)
			}
		})
	}
}
