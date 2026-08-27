package main

import (
	"calculator-app/internal/handler"
	"calculator-app/internal/middleware"
	"log"
	"net/http"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/calculate", handler.Calculate)

	// Chain middlewares: Logger -> CORS -> Handler
	// Logger logs all requests
	// CORS adds CORS headers to all responses
	// Handler handles the request
	// Ensures request gets processed by all middlewares before hitting a route
	root := middleware.Chain(mux, middleware.Logger, middleware.CORS)

	log.Println("Calculator API server starting on :8080")
	if err := http.ListenAndServe(":8080", root); err != nil {
		log.Fatal("Server failed to start: ", err)
	}
}
