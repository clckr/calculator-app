package calculator

import (
	"math"
	"testing"
)

func TestAdd(t *testing.T) {
	tests := []struct {
		name     string
		a, b     float64
		expected float64
	}{
		{"positive numbers", 2, 3, 5},
		{"negative numbers", -2, -3, -5},
		{"mixed signs", -2, 3, 1},
		{"zeros", 0, 0, 0},
		{"decimal numbers", 2.5, 3.5, 6},
		{"large numbers", 1e10, 1e10, 2e10},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Add(tt.a, tt.b)
			if result != tt.expected {
				t.Errorf("Add(%v, %v) = %v; want %v", tt.a, tt.b, result, tt.expected)
			}
		})
	}
}

func TestSubtract(t *testing.T) {
	tests := []struct {
		name     string
		a, b     float64
		expected float64
	}{
		{"positive numbers", 5, 3, 2},
		{"negative numbers", -5, -3, -2},
		{"mixed signs", 5, -3, 8},
		{"zeros", 0, 0, 0},
		{"decimal numbers", 5.5, 3.5, 2},
		{"same numbers", 10, 10, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Subtract(tt.a, tt.b)
			if result != tt.expected {
				t.Errorf("Subtract(%v, %v) = %v; want %v", tt.a, tt.b, result, tt.expected)
			}
		})
	}
}

func TestMultiply(t *testing.T) {
	tests := []struct {
		name     string
		a, b     float64
		expected float64
	}{
		{"positive numbers", 2, 3, 6},
		{"negative numbers", -2, -3, 6},
		{"mixed signs", -2, 3, -6},
		{"zeros", 0, 5, 0},
		{"decimal numbers", 2.5, 4, 10},
		{"identity", 5, 1, 5},
		{"large numbers", 1e5, 1e5, 1e10},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Multiply(tt.a, tt.b)
			if result != tt.expected {
				t.Errorf("Multiply(%v, %v) = %v; want %v", tt.a, tt.b, result, tt.expected)
			}
		})
	}
}

func TestDivide(t *testing.T) {
	tests := []struct {
		name        string
		a, b        float64
		expected    float64
		expectError bool
		errorMsg    string
	}{
		{"positive numbers", 6, 3, 2, false, ""},
		{"negative numbers", -6, -3, 2, false, ""},
		{"mixed signs", -6, 3, -2, false, ""},
		{"decimal result", 5, 2, 2.5, false, ""},
		{"division by zero", 5, 0, 0, true, "Division by zero is not allowed."},
		{"zero dividend", 0, 5, 0, false, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Divide(tt.a, tt.b)
			if tt.expectError {
				if err == nil {
					t.Errorf("Divide(%v, %v) expected error, got nil", tt.a, tt.b)
				}
				if err.Error() != tt.errorMsg {
					t.Errorf("Divide(%v, %v) error = %v; want %v", tt.a, tt.b, err.Error(), tt.errorMsg)
				}
			} else {
				if err != nil {
					t.Errorf("Divide(%v, %v) unexpected error: %v", tt.a, tt.b, err)
				}
				if result != tt.expected {
					t.Errorf("Divide(%v, %v) = %v; want %v", tt.a, tt.b, result, tt.expected)
				}
			}
		})
	}
}

func TestSqrt(t *testing.T) {
	tests := []struct {
		name        string
		a           float64
		expected    float64
		expectError bool
		errorMsg    string
	}{
		{"perfect square", 4, 2, false, ""},
		{"non-perfect square", 2, math.Sqrt(2), false, ""},
		{"zero", 0, 0, false, ""},
		{"decimal", 2.25, 1.5, false, ""},
		{"negative number", -4, 0, true, "Square root of negative number is not allowed."},
		{"large number", 10000, 100, false, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Sqrt(tt.a)
			if tt.expectError {
				if err == nil {
					t.Errorf("Sqrt(%v) expected error, got nil", tt.a)
				}
				if err.Error() != tt.errorMsg {
					t.Errorf("Sqrt(%v) error = %v; want %v", tt.a, err.Error(), tt.errorMsg)
				}
			} else {
				if err != nil {
					t.Errorf("Sqrt(%v) unexpected error: %v", tt.a, err)
				}
				// Use approximate comparison for floating point
				if math.Abs(result-tt.expected) > 1e-9 {
					t.Errorf("Sqrt(%v) = %v; want %v", tt.a, result, tt.expected)
				}
			}
		})
	}
}

func TestPower(t *testing.T) {
	tests := []struct {
		name     string
		a, b     float64
		expected float64
	}{
		{"square", 2, 2, 4},
		{"cube", 2, 3, 8},
		{"power of zero", 5, 0, 1},
		{"zero base", 0, 5, 0},
		{"negative exponent", 4, -1, 0.25},
		{"fractional exponent", 4, 0.5, 2},
		{"negative base", -2, 3, -8},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Power(tt.a, tt.b)
			// Use approximate comparison for floating point
			if math.Abs(result-tt.expected) > 1e-9 {
				t.Errorf("Power(%v, %v) = %v; want %v", tt.a, tt.b, result, tt.expected)
			}
		})
	}
}

func TestPercentage(t *testing.T) {
	tests := []struct {
		name        string
		a, b        float64
		expected    float64
		expectError bool
		errorMsg    string
	}{
		{"basic percentage", 20, 50, 10, false, ""},
		{"hundred percent", 100, 50, 50, false, ""},
		{"zero percentage", 0, 50, 0, false, ""},
		{"decimal percentage", 12.5, 80, 10, false, ""},
		{"zero base", 50, 0, 0, true, "Division by zero is not allowed."},
		{"negative percentage", -20, 50, -10, false, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Percentage(tt.a, tt.b)
			if tt.expectError {
				if err == nil {
					t.Errorf("Percentage(%v, %v) expected error, got nil", tt.a, tt.b)
				}
				if err.Error() != tt.errorMsg {
					t.Errorf("Percentage(%v, %v) error = %v; want %v", tt.a, tt.b, err.Error(), tt.errorMsg)
				}
			} else {
				if err != nil {
					t.Errorf("Percentage(%v, %v) unexpected error: %v", tt.a, tt.b, err)
				}
				if result != tt.expected {
					t.Errorf("Percentage(%v, %v) = %v; want %v", tt.a, tt.b, result, tt.expected)
				}
			}
		})
	}
}

func TestCalculate(t *testing.T) {
	tests := []struct {
		name        string
		operation   Operation
		a, b        float64
		expected    float64
		expectError bool
		errorMsg    string
	}{
		{"add operation", OperationAdd, 2, 3, 5, false, ""},
		{"subtract operation", OperationSubtract, 5, 3, 2, false, ""},
		{"multiply operation", OperationMultiply, 2, 3, 6, false, ""},
		{"divide operation", OperationDivide, 6, 3, 2, false, ""},
		{"divide by zero", OperationDivide, 6, 0, 0, true, "Division by zero is not allowed."},
		{"sqrt operation", OperationSqrt, 4, 0, 2, false, ""},
		{"sqrt negative", OperationSqrt, -4, 0, 0, true, "Square root of negative number is not allowed."},
		{"power operation", OperationPower, 2, 3, 8, false, ""},
		{"percentage operation", OperationPercentage, 20, 50, 10, false, ""},
		{"percentage zero base", OperationPercentage, 20, 0, 0, true, "Division by zero is not allowed."},
		{"unknown operation", Operation("unknown"), 2, 3, 0, true, "Unknown operation."},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Calculate(tt.operation, tt.a, tt.b)
			if tt.expectError {
				if err == nil {
					t.Errorf("Calculate(%v, %v, %v) expected error, got nil", tt.operation, tt.a, tt.b)
				}
				if err.Error() != tt.errorMsg {
					t.Errorf("Calculate(%v, %v, %v) error = %v; want %v", tt.operation, tt.a, tt.b, err.Error(), tt.errorMsg)
				}
			} else {
				if err != nil {
					t.Errorf("Calculate(%v, %v, %v) unexpected error: %v", tt.operation, tt.a, tt.b, err)
				}
				// Use approximate comparison for operations that might produce floating point results
				if math.Abs(result-tt.expected) > 1e-9 {
					t.Errorf("Calculate(%v, %v, %v) = %v; want %v", tt.operation, tt.a, tt.b, result, tt.expected)
				}
			}
		})
	}
}
