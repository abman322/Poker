package main

import (
	"log"
	"net/http"
	"os"

	"poker/internal/api"
	"poker/internal/service"
)

func main() {
	// Get port from environment or default to 8080
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Initialize services
	evaluator := service.NewEvaluator()
	comparator := service.NewComparator(evaluator)
	simulator := service.NewSimulator(evaluator)

	// Initialize API handler
	handler := api.NewHandler(evaluator, comparator, simulator)

	// Create router with CORS middleware
	router := api.NewRouter(handler)

	log.Printf("Starting server on port %s", port)
	if err := http.ListenAndServe(":"+port, router); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
