package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"calculator-app/internal/calculator"
)

// calculateRequest contains the shape of the incoming JSON body.
type calculateRequest struct {
	Operation string  `json:"operation"`   // e.g., "add", "subtract"
	A         float64 `json:"a"`           // first operand
	B         float64 `json:"b,omitempty"` // second operand (optional for some operations)
}

// calculateResponse is the shape of the JSON response.
type calculateResponse struct {
	Result float64 `json:"result"`
}

// errorResponse is the shape of the JSON error response.
type errorResponse struct {
	Error string `json:"error"`
}

// Calculate handles POST /calculate requests.
func Calculate(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var req calculateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid JSON body.")
		return
	}

	if req.Operation == "" {
		writeError(w, http.StatusBadRequest, "Operation is required.")
		return
	}

	// Handle optional second operand, default to 0 if not provided
	var b float64
	if req.B != 0 {
		b = req.B
	}

	// Perform the calculation
	result, err := calculator.Calculate(calculator.Operation(req.Operation), req.A, b)
	if err != nil {
		status := statusForError(err)
		writeError(w, status, err.Error())
		return
	}

	// Return the result
	json.NewEncoder(w).Encode(calculateResponse{Result: result})
}

// statusForError maps calculation errors to HTTP status codes
// unknown/unexpected errors default to 500, client-caused errors default to 400 (bad operation, div by zero, negative sqrt).
func statusForError(err error) int {
	switch {
	case errors.Is(err, calculator.ErrDivisionByZero),
		errors.Is(err, calculator.ErrNegativeSqrt),
		errors.Is(err, calculator.ErrUnknownOperation):
		return http.StatusBadRequest
	default:
		return http.StatusInternalServerError
	}
}

// writeError writes a standardized error response.
func writeError(w http.ResponseWriter, status int, message string) {
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(errorResponse{Error: message})
}
