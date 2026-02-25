package api

import (
	"net/http"
	"os"
	"strings"

	"github.com/gorilla/mux"
)

// NewRouter creates a new router with all routes and middleware
func NewRouter(handler *Handler) http.Handler {
	r := mux.NewRouter()

	// API v1 routes
	api := r.PathPrefix("/api/v1").Subrouter()
	api.HandleFunc("/health", handler.Health).Methods(http.MethodGet, http.MethodOptions)
	api.HandleFunc("/evaluate", handler.Evaluate).Methods(http.MethodPost, http.MethodOptions)
	api.HandleFunc("/compare", handler.Compare).Methods(http.MethodPost, http.MethodOptions)
	api.HandleFunc("/probability", handler.Probability).Methods(http.MethodPost, http.MethodOptions)

	// Wrap with CORS middleware
	return corsMiddleware(r)
}

// corsMiddleware adds CORS headers to responses
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")

		// Get allowed origins from environment or use defaults
		allowedOrigins := getAllowedOrigins()

		// Check if origin is allowed
		allowed := false
		for _, o := range allowedOrigins {
			if o == "*" || o == origin {
				allowed = true
				break
			}
		}

		if allowed && origin != "" {
			w.Header().Set("Access-Control-Allow-Origin", origin)
		} else if len(allowedOrigins) > 0 && allowedOrigins[0] == "*" {
			w.Header().Set("Access-Control-Allow-Origin", "*")
		}

		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Requested-With")
		w.Header().Set("Access-Control-Max-Age", "86400") // 24 hours

		// Handle preflight requests
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// getAllowedOrigins returns the list of allowed CORS origins
func getAllowedOrigins() []string {
	// Check environment variable for custom origins
	originsEnv := os.Getenv("CORS_ORIGINS")
	if originsEnv != "" {
		return strings.Split(originsEnv, ",")
	}

	// Default allowed origins
	return []string{
		"*", // Allow all origins in development
		"http://localhost:3000",
		"http://localhost:8080",
		"http://localhost:5000",
		"http://127.0.0.1:3000",
		"http://127.0.0.1:8080",
		"http://127.0.0.1:5000",
	}
}
