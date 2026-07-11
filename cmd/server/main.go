package main

import (
	"fmt"
	"log"
	"net/http"

	"api-gateway/internal/auth"
	"api-gateway/internal/config"
	"api-gateway/internal/discovery"
	"api-gateway/internal/handler"
	"api-gateway/internal/router"
)

func main() {
	cfg := config.LoadConfig()

	// Initialize authentication service
	authSvc := auth.NewAuthService(cfg.UserMgtURL, cfg.JWTSecret)

	// Initialize API discovery
	discoverySvc := discovery.NewDiscoveryService(
		cfg.UserMgtURL,
		cfg.LoggerURL,
	)

	// Initialize handlers
	authHandler := handler.NewAuthHandler(authSvc)
	apiHandler := handler.NewAPIHandler(discoverySvc)
	proxyHandler := handler.NewProxyHandler(authSvc, cfg.UserMgtURL, cfg.LoggerURL)
	configHandler := handler.NewConfigHandler(cfg)
	templateHandler, err := handler.NewTemplateHandler(cfg.TemplateDir)
	if err != nil {
		log.Fatalf("failed to initialize template handler: %v", err)
	}
	healthHandler := handler.NewHealthHandler()

	// Setup router
	r := router.NewRouter(
		authHandler,
		apiHandler,
		proxyHandler,
		configHandler,
		templateHandler,
		healthHandler,
	)

	// Serve static files for web dashboard
	r.PathPrefix("/").Handler(http.FileServer(http.Dir("./web/build")))

	// Start server
	addr := fmt.Sprintf(":%d", cfg.Port)
	log.Printf("API Gateway listening on %s", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
