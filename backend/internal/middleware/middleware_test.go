package middleware

import (
	"bytes"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCORS(t *testing.T) {
	tests := []struct {
		name           string
		method         string
		expectedStatus int
		handlerCalled  bool
	}{
		{
			name:           "OPTIONS preflight request",
			method:         http.MethodOptions,
			expectedStatus: http.StatusOK,
			handlerCalled:  false,
		},
		{
			name:           "POST request",
			method:         http.MethodPost,
			expectedStatus: http.StatusOK,
			handlerCalled:  true,
		},
		{
			name:           "GET request",
			method:         http.MethodGet,
			expectedStatus: http.StatusOK,
			handlerCalled:  true,
		},
		{
			name:           "PUT request",
			method:         http.MethodPut,
			expectedStatus: http.StatusOK,
			handlerCalled:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handlerCalled := false
			nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				handlerCalled = true
				w.WriteHeader(http.StatusOK)
			})

			corsMiddleware := CORS(nextHandler)
			req := httptest.NewRequest(tt.method, "/test", nil)
			rr := httptest.NewRecorder()

			corsMiddleware.ServeHTTP(rr, req)

			// Check status code
			if rr.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, rr.Code)
			}

			// Check if handler was called
			if handlerCalled != tt.handlerCalled {
				t.Errorf("Expected handler to be called: %v, got: %v", tt.handlerCalled, handlerCalled)
			}

			// Check CORS headers
			expectedHeaders := map[string]string{
				"Access-Control-Allow-Origin":  "*",
				"Access-Control-Allow-Methods": "POST, OPTIONS",
				"Access-Control-Allow-Headers": "Content-Type",
			}

			for header, expectedValue := range expectedHeaders {
				actualValue := rr.Header().Get(header)
				if actualValue != expectedValue {
					t.Errorf("Expected header '%s' to be '%s', got '%s'", header, expectedValue, actualValue)
				}
			}
		})
	}
}

func TestLogger(t *testing.T) {
	// Capture log output
	var logBuf bytes.Buffer
	log.SetOutput(&logBuf)
	defer log.SetOutput(nil) // Reset to default

	handlerCalled := false
	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handlerCalled = true
		w.WriteHeader(http.StatusOK)
	})

	loggerMiddleware := Logger(nextHandler)
	req := httptest.NewRequest(http.MethodPost, "/test", nil)
	rr := httptest.NewRecorder()

	loggerMiddleware.ServeHTTP(rr, req)

	// Check if handler was called
	if !handlerCalled {
		t.Error("Expected handler to be called")
	}

	// Check status code
	if rr.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, rr.Code)
	}

	// Check log output
	logOutput := logBuf.String()
	if !strings.Contains(logOutput, "POST") {
		t.Error("Expected log to contain method 'POST'")
	}
	if !strings.Contains(logOutput, "/test") {
		t.Error("Expected log to contain path '/test'")
	}
	if !strings.Contains(logOutput, "200") {
		t.Error("Expected log to contain status code '200'")
	}
}

func TestLoggerWithDifferentStatusCodes(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
	}{
		{
			name:       "200 OK",
			statusCode: http.StatusOK,
		},
		{
			name:       "404 Not Found",
			statusCode: http.StatusNotFound,
		},
		{
			name:       "500 Internal Server Error",
			statusCode: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var logBuf bytes.Buffer
			log.SetOutput(&logBuf)

			nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tt.statusCode)
			})

			loggerMiddleware := Logger(nextHandler)
			req := httptest.NewRequest(http.MethodGet, "/test", nil)
			rr := httptest.NewRecorder()

			loggerMiddleware.ServeHTTP(rr, req)

			logOutput := logBuf.String()
			// Check if the log contains the status code (200, 404, 500, etc.)
			statusStr := string(rune('0' + tt.statusCode/100)) // Extract first digit (2, 4, 5)
			if !strings.Contains(logOutput, statusStr) {
				t.Errorf("Expected log to contain status code for %d, got: %s", tt.statusCode, logOutput)
			}

			log.SetOutput(nil)
		})
	}
}

func TestResponseRecorder(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
	}{
		{
			name:       "200 OK",
			statusCode: http.StatusOK,
		},
		{
			name:       "404 Not Found",
			statusCode: http.StatusNotFound,
		},
		{
			name:       "500 Internal Server Error",
			statusCode: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rr := httptest.NewRecorder()
			rec := &responseRecorder{ResponseWriter: rr, status: http.StatusOK}

			rec.WriteHeader(tt.statusCode)

			// Check status code was captured
			if rec.status != tt.statusCode {
				t.Errorf("Expected status %d, got %d", tt.statusCode, rec.status)
			}

			// Check status code was written to response
			if rr.Code != tt.statusCode {
				t.Errorf("Expected response status %d, got %d", tt.statusCode, rr.Code)
			}
		})
	}
}

func TestResponseRecorderDefaultStatus(t *testing.T) {
	rr := httptest.NewRecorder()
	rec := &responseRecorder{ResponseWriter: rr, status: http.StatusOK}

	// Don't call WriteHeader, should use default
	// Write some content to trigger default status
	rec.Write([]byte("test"))

	// Default status should be http.StatusOK if WriteHeader wasn't called
	if rec.status != http.StatusOK {
		t.Errorf("Expected default status %d, got %d", http.StatusOK, rec.status)
	}
}

func TestChain(t *testing.T) {
	tests := []struct {
		name              string
		middlewares       []func(http.Handler) http.Handler
		expectedCallOrder []string
	}{
		{
			name:              "no middlewares",
			middlewares:       []func(http.Handler) http.Handler{},
			expectedCallOrder: []string{"handler"},
		},
		{
			name: "single middleware",
			middlewares: []func(http.Handler) http.Handler{
				func(next http.Handler) http.Handler {
					return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
						w.Header().Set("X-Middleware-1", "true")
						next.ServeHTTP(w, r)
					})
				},
			},
			expectedCallOrder: []string{"middleware1", "handler"},
		},
		{
			name: "multiple middlewares",
			middlewares: []func(http.Handler) http.Handler{
				func(next http.Handler) http.Handler {
					return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
						w.Header().Set("X-Middleware-1", "true")
						next.ServeHTTP(w, r)
					})
				},
				func(next http.Handler) http.Handler {
					return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
						w.Header().Set("X-Middleware-2", "true")
						next.ServeHTTP(w, r)
					})
				},
			},
			expectedCallOrder: []string{"middleware1", "middleware2", "handler"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var callOrder []string

			handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				callOrder = append(callOrder, "handler")
				w.WriteHeader(http.StatusOK)
			})

			// Wrap middlewares to track call order
			wrappedMiddlewares := make([]func(http.Handler) http.Handler, len(tt.middlewares))
			for i, mw := range tt.middlewares {
				index := i // Capture loop variable
				wrappedMiddlewares[i] = func(next http.Handler) http.Handler {
					return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
						callOrder = append(callOrder, "middleware"+string(rune('1'+index)))
						mw(next).ServeHTTP(w, r)
					})
				}
			}

			chained := Chain(handler, wrappedMiddlewares...)
			req := httptest.NewRequest(http.MethodGet, "/test", nil)
			rr := httptest.NewRecorder()

			chained.ServeHTTP(rr, req)

			// Check call order
			if len(callOrder) != len(tt.expectedCallOrder) {
				t.Errorf("Expected %d calls, got %d", len(tt.expectedCallOrder), len(callOrder))
			}

			for i, expected := range tt.expectedCallOrder {
				if i >= len(callOrder) || callOrder[i] != expected {
					t.Errorf("Expected call order %v, got %v", tt.expectedCallOrder, callOrder)
					break
				}
			}
		})
	}
}

func TestChainWithCORSAndLogger(t *testing.T) {
	// Test the actual middlewares from the package
	var logBuf bytes.Buffer
	log.SetOutput(&logBuf)
	defer log.SetOutput(nil)

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	// Chain CORS and Logger (order in main.go: Logger -> CORS -> Handler)
	chained := Chain(handler, Logger, CORS)

	req := httptest.NewRequest(http.MethodPost, "/api/calculate", nil)
	rr := httptest.NewRecorder()

	chained.ServeHTTP(rr, req)

	// Check CORS headers are set
	if rr.Header().Get("Access-Control-Allow-Origin") != "*" {
		t.Error("Expected CORS headers to be set")
	}

	// Check status code
	if rr.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, rr.Code)
	}

	// Check log output
	logOutput := logBuf.String()
	if !strings.Contains(logOutput, "POST") {
		t.Error("Expected log to contain method 'POST'")
	}
	if !strings.Contains(logOutput, "/api/calculate") {
		t.Error("Expected log to contain path '/api/calculate'")
	}
}

func TestChainWithCORSPreflight(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	chained := Chain(handler, CORS)

	req := httptest.NewRequest(http.MethodOptions, "/api/calculate", nil)
	rr := httptest.NewRecorder()

	chained.ServeHTTP(rr, req)

	// Check CORS headers are set
	if rr.Header().Get("Access-Control-Allow-Origin") != "*" {
		t.Error("Expected CORS headers to be set")
	}

	// Check status code is 200 OK for preflight
	if rr.Code != http.StatusOK {
		t.Errorf("Expected status %d for OPTIONS, got %d", http.StatusOK, rr.Code)
	}
}

func TestMiddlewareExecutionOrder(t *testing.T) {
	var executionOrder []string

	middleware1 := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			executionOrder = append(executionOrder, "middleware1-start")
			next.ServeHTTP(w, r)
			executionOrder = append(executionOrder, "middleware1-end")
		})
	}

	middleware2 := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			executionOrder = append(executionOrder, "middleware2-start")
			next.ServeHTTP(w, r)
			executionOrder = append(executionOrder, "middleware2-end")
		})
	}

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		executionOrder = append(executionOrder, "handler")
		w.WriteHeader(http.StatusOK)
	})

	// Chain: middleware1 -> middleware2 -> handler
	chained := Chain(handler, middleware1, middleware2)

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	rr := httptest.NewRecorder()

	chained.ServeHTTP(rr, req)

	// Expected order: middleware1-start, middleware2-start, handler, middleware2-end, middleware1-end
	expectedOrder := []string{
		"middleware1-start",
		"middleware2-start",
		"handler",
		"middleware2-end",
		"middleware1-end",
	}

	if len(executionOrder) != len(expectedOrder) {
		t.Errorf("Expected %d execution steps, got %d", len(expectedOrder), len(executionOrder))
	}

	for i, expected := range expectedOrder {
		if i >= len(executionOrder) || executionOrder[i] != expected {
			t.Errorf("Expected execution order %v, got %v", expectedOrder, executionOrder)
			break
		}
	}
}
