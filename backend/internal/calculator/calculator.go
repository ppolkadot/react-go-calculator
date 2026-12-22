package calculator

import (
	"errors"
	"math"
)

var ErrDivisionByZero = errors.New("division by zero is undefined")

func Calculate(operation string, operands []float64) (float64, error) {
	if len(operands) != 2 {
		return 0, errors.New("enter exactly two numbers")
	}
	left, right := operands[0], operands[1]
	if !isFinite(left) || !isFinite(right) {
		return 0, errors.New("both operands must be finite numbers")
	}
	var result float64
	switch operation {
	case "add":
		result = left + right
	case "subtract":
		result = left - right
	case "multiply":
		result = left * right
	case "divide":
		if right == 0 {
			return 0, ErrDivisionByZero
		}
		result = left / right
	default:
		return 0, errors.New("choose add, subtract, multiply, or divide")
	}
	if !isFinite(result) {
		return 0, errors.New("result is out of range")
	}
	return result, nil
}

func isFinite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}
