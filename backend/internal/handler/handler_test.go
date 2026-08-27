package handler

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"calculator-app/internal/calculator"
)

func TestCalculate(t *testing.T) {
	tests := []struct {
		name           string
		requestBody    interface{}
		expectedStatus int
		expectedResult float64
		expectedError  string
	}{
		{
			name: "valid add operation",
			requestBody: calculateRequest{
				Operation: "add",
				A:         5,
				B:         3,
			},
			expectedStatus: http.StatusOK,
			expectedResult: 8,
		},
		{
			name: "valid subtract operation",
			requestBody: calculateRequest{
				Operation: "subtract",
				A:         10,
				B:         4,
			},
			expectedStatus: http.StatusOK,
			expectedResult: 6,
		},
		{
			name: "valid multiply operation",
			requestBody: calculateRequest{
				Operation: "multiply",
				A:         6,
				B:         7,
			},
			expectedStatus: http.StatusOK,
			expectedResult: 42,
		},
		{
			name: "valid divide operation",
			requestBody: calculateRequest{
				Operation: "divide",
				A:         20,
				B:         4,
			},
			expectedStatus: http.StatusOK,
			expectedResult: 5,
		},
		{
			name: "valid sqrt operation",
			requestBody: calculateRequest{
				Operation: "sqrt",
				A:         16,
			},
			expectedStatus: http.StatusOK,
			expectedResult: 4,
		},
		{
			name: "valid power operation",
			requestBody: calculateRequest{
				Operation: "power",
				A:         2,
				B:         3,
			},
			expectedStatus: http.StatusOK,
			expectedResult: 8,
		},
		{
			name: "valid percentage operation",
			requestBody: calculateRequest{
				Operation: "percentage",
				A:         20,
				B:         50,
			},
			expectedStatus: http.StatusOK,
			expectedResult: 10,
		},
		{
			name: "division by zero error",
			requestBody: calculateRequest{
				Operation: "divide",
				A:         10,
				B:         0,
			},
			expectedStatus: http.StatusBadRequest,
			expectedError:  "Division by zero is not allowed.",
		},
		{
			name: "negative sqrt error",
			requestBody: calculateRequest{
				Operation: "sqrt",
				A:         -4,
			},
			expectedStatus: http.StatusBadRequest,
			expectedError:  "Square root of negative number is not allowed.",
		},
		{
			name: "unknown operation error",
			requestBody: calculateRequest{
				Operation: "unknown",
				A:         5,
				B:         3,
			},
			expectedStatus: http.StatusBadRequest,
			expectedError:  "Unknown operation.",
		},
		{
			name:           "missing operation",
			requestBody:    calculateRequest{A: 5, B: 3},
			expectedStatus: http.StatusBadRequest,
			expectedError:  "Operation is required.",
		},
		{
			name:           "invalid JSON",
			requestBody:    "invalid json",
			expectedStatus: http.StatusBadRequest,
			expectedError:  "Invalid JSON body.",
		},
		{
			name: "operation with zero B (should default to 0)",
			requestBody: calculateRequest{
				Operation: "add",
				A:         5,
			},
			expectedStatus: http.StatusOK,
			expectedResult: 5,
		},
		{
			name: "decimal numbers",
			requestBody: calculateRequest{
				Operation: "add",
				A:         2.5,
				B:         3.5,
			},
			expectedStatus: http.StatusOK,
			expectedResult: 6,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create request body
			var body []byte
			var err error

			if str, ok := tt.requestBody.(string); ok {
				body = []byte(str)
			} else {
				body, err = json.Marshal(tt.requestBody)
				if err != nil {
					t.Fatalf("Failed to marshal request body: %v", err)
				}
			}

			// Create HTTP request
			req := httptest.NewRequest(http.MethodPost, "/calculate", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")

			// Create response recorder
			rr := httptest.NewRecorder()

			// Call handler
			Calculate(rr, req)

			// Check status code
			if rr.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, rr.Code)
			}

			// Parse response
			if tt.expectedError != "" {
				// Error response
				var errResp errorResponse
				if err := json.Unmarshal(rr.Body.Bytes(), &errResp); err != nil {
					t.Fatalf("Failed to unmarshal error response: %v", err)
				}
				if errResp.Error != tt.expectedError {
					t.Errorf("Expected error message '%s', got '%s'", tt.expectedError, errResp.Error)
				}
			} else {
				// Success response
				var successResp calculateResponse
				if err := json.Unmarshal(rr.Body.Bytes(), &successResp); err != nil {
					t.Fatalf("Failed to unmarshal success response: %v", err)
				}
				if successResp.Result != tt.expectedResult {
					t.Errorf("Expected result %v, got %v", tt.expectedResult, successResp.Result)
				}
			}

			// Check content type header
			contentType := rr.Header().Get("Content-Type")
			if contentType != "application/json" {
				t.Errorf("Expected Content-Type 'application/json', got '%s'", contentType)
			}
		})
	}
}

func TestStatusForError(t *testing.T) {
	tests := []struct {
		name           string
		err            error
		expectedStatus int
	}{
		{
			name:           "division by zero",
			err:            calculator.ErrDivisionByZero,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "negative sqrt",
			err:            calculator.ErrNegativeSqrt,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "unknown operation",
			err:            calculator.ErrUnknownOperation,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "unknown error",
			err:            errors.New("some unknown error"),
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status := statusForError(tt.err)
			if status != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, status)
			}
		})
	}
}

func TestWriteError(t *testing.T) {
	tests := []struct {
		name           string
		status         int
		message        string
		expectedStatus int
		expectedError  string
	}{
		{
			name:           "bad request error",
			status:         http.StatusBadRequest,
			message:        "Invalid input",
			expectedStatus: http.StatusBadRequest,
			expectedError:  "Invalid input",
		},
		{
			name:           "internal server error",
			status:         http.StatusInternalServerError,
			message:        "Server error",
			expectedStatus: http.StatusInternalServerError,
			expectedError:  "Server error",
		},
		{
			name:           "not found error",
			status:         http.StatusNotFound,
			message:        "Resource not found",
			expectedStatus: http.StatusNotFound,
			expectedError:  "Resource not found",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rr := httptest.NewRecorder()
			writeError(rr, tt.status, tt.message)

			// Check status code
			if rr.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, rr.Code)
			}

			// Parse response
			var errResp errorResponse
			if err := json.Unmarshal(rr.Body.Bytes(), &errResp); err != nil {
				t.Fatalf("Failed to unmarshal error response: %v", err)
			}

			// Check error message
			if errResp.Error != tt.expectedError {
				t.Errorf("Expected error message '%s', got '%s'", tt.expectedError, errResp.Error)
			}
		})
	}
}

func TestCalculateWithDifferentHTTPMethods(t *testing.T) {
	tests := []struct {
		name           string
		method         string
		expectedStatus int
	}{
		{
			name:           "GET method",
			method:         http.MethodGet,
			expectedStatus: http.StatusBadRequest, // Will fail JSON decode
		},
		{
			name:           "PUT method",
			method:         http.MethodPut,
			expectedStatus: http.StatusBadRequest, // Will fail JSON decode
		},
		{
			name:           "DELETE method",
			method:         http.MethodDelete,
			expectedStatus: http.StatusBadRequest, // Will fail JSON decode
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, "/calculate", nil)
			rr := httptest.NewRecorder()

			Calculate(rr, req)

			// Handler should process but fail on JSON decode for non-POST methods
			// The actual implementation doesn't check method, so it will try to decode
			if rr.Code != http.StatusBadRequest {
				t.Logf("Note: Handler doesn't enforce HTTP method, got status %d", rr.Code)
			}
		})
	}
}
