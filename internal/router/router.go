package router

import (
	"net/http"

	"github.com/gorilla/mux"

	"api-gateway/internal/handler"
)

// NewRouter wires up all routes with middleware
func NewRouter(
	authHandler *handler.AuthHandler,
	apiHandler *handler.APIHandler,
	proxyHandler *handler.ProxyHandler,
	configHandler *handler.ConfigHandler,
	templateHandler *handler.TemplateHandler,
	healthHandler *handler.HealthHandler,
) *mux.Router {
	r := mux.NewRouter()

	// Global middleware
	r.Use(corsMiddleware)
	r.Use(contentTypeMiddleware)

	// Health endpoints
	r.HandleFunc("/health", healthHandler.Health).Methods("GET")
	r.HandleFunc("/ready", healthHandler.Ready).Methods("GET")

	// Auth endpoints (no auth required)
	authRouter := r.PathPrefix("/api/v1/auth").Subrouter()
	authRouter.HandleFunc("/login", authHandler.Login).Methods("POST")
	authRouter.HandleFunc("/logout", authHandler.Logout).Methods("POST")
	authRouter.HandleFunc("/me", authHandler.GetMe).Methods("GET")

	// Protected API routes
	api := r.PathPrefix("/api/v1").Subrouter()
	api.Use(authMiddleware)

	// API discovery endpoints
	api.HandleFunc("/services", apiHandler.ListServices).Methods("GET")
	api.HandleFunc("/services/{service}/endpoints", apiHandler.GetServiceEndpoints).Methods("GET")
	api.HandleFunc("/apis", apiHandler.ListAPIs).Methods("GET")

	// Playground/execution endpoints
	api.HandleFunc("/playground/request", proxyHandler.ExecuteRequest).Methods("POST")
	api.HandleFunc("/playground/history", proxyHandler.GetHistory).Methods("GET")

	// Configuration endpoints
	api.HandleFunc("/config", configHandler.GetConfig).Methods("GET")

	// Template endpoints
	api.HandleFunc("/templates", templateHandler.ListTemplates).Methods("GET")
	api.HandleFunc("/templates/{templateId}", templateHandler.GetTemplate).Methods("GET")

	return r
}

// corsMiddleware adds CORS headers
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// contentTypeMiddleware ensures JSON content type
func contentTypeMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		next.ServeHTTP(w, r)
	})
}

// authMiddleware validates JWT tokens
func authMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			http.Error(w, `{"error":"Unauthorized"}`, http.StatusUnauthorized)
			return
		}

		// For now, just check if header exists
		// In production, validate the token here
		next.ServeHTTP(w, r)
	})
}
