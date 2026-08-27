package calculator

import (
	"errors"
	"math"
)

// Error definitions for calculator operations
var (
	ErrDivisionByZero   = errors.New("Division by zero is not allowed.")
	ErrNegativeSqrt     = errors.New("Square root of negative number is not allowed.")
	ErrUnknownOperation = errors.New("Unknown operation.")
	ErrInvalidInput     = errors.New("Invalid input.")
)

// Add returns a + b
func Add(a, b float64) float64 {
	return a + b
}

// Subtract returns a - b
func Subtract(a, b float64) float64 {
	return a - b
}

// Multiply returns a * b
func Multiply(a, b float64) float64 {
	return a * b
}

// Divide returns a / b, or an error if b is 0
func Divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, ErrDivisionByZero
	}
	return a / b, nil
}

// Sqrt returns the square root of a, or an error if a is negative
func Sqrt(a float64) (float64, error) {
	if a < 0 {
		return 0, ErrNegativeSqrt
	}
	return math.Sqrt(a), nil
}

// Power returns a raised to the power of b
func Power(a, b float64) float64 {
	return math.Pow(a, b)
}

// Percentage returns a as a percentage of b, or an error if b is 0
func Percentage(a, b float64) (float64, error) {
	if b == 0 {
		return 0, ErrDivisionByZero
	}
	return a * b / 100, nil
}

// Operation represents a calculator operation
type Operation string

const (
	OperationAdd        Operation = "add"
	OperationSubtract   Operation = "subtract"
	OperationMultiply   Operation = "multiply"
	OperationDivide     Operation = "divide"
	OperationSqrt       Operation = "sqrt"
	OperationPower      Operation = "power"
	OperationPercentage Operation = "percentage"
)

// Calculate dispatches the appropriate calculator function based on the operation, b is only used for operations that require two operands
func Calculate(operation Operation, a, b float64) (float64, error) {
	switch operation {
	case OperationAdd:
		return Add(a, b), nil
	case OperationSubtract:
		return Subtract(a, b), nil
	case OperationMultiply:
		return Multiply(a, b), nil
	case OperationDivide:
		return Divide(a, b)
	case OperationSqrt:
		return Sqrt(a)
	case OperationPower:
		return Power(a, b), nil
	case OperationPercentage:
		return Percentage(a, b)
	default:
		return 0, ErrUnknownOperation
	}
}
