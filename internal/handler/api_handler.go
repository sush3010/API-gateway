package handler

import (
	"encoding/json"
	"net/http"

	"api-gateway/internal/discovery"
	"api-gateway/internal/models"

	"github.com/gorilla/mux"
)

type APIHandler struct {
	discoverySvc *discovery.DiscoveryService
}

func NewAPIHandler(discoverySvc *discovery.DiscoveryService) *APIHandler {
	return &APIHandler{
		discoverySvc: discoverySvc,
	}
}

// ListServices returns all discovered services
func (h *APIHandler) ListServices(w http.ResponseWriter, r *http.Request) {
	services := h.discoverySvc.GetServices()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"services": services,
		"count":    len(services),
	})
}

// ListAPIs returns all discovered APIs
func (h *APIHandler) ListAPIs(w http.ResponseWriter, r *http.Request) {
	var endpoints []models.Endpoint

	services := h.discoverySvc.GetServices()
	for _, svc := range services {
		endpoints = append(endpoints, svc.Endpoints...)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"endpoints": endpoints,
		"count":     len(endpoints),
	})
}

// GetServiceEndpoints returns endpoints for a specific service
func (h *APIHandler) GetServiceEndpoints(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	serviceName := vars["service"]

	services := h.discoverySvc.GetServices()
	for _, svc := range services {
		if svc.Name == serviceName {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]interface{}{
				"service":   svc.Name,
				"endpoints": svc.Endpoints,
				"count":     len(svc.Endpoints),
			})
			return
		}
	}

	http.Error(w, "Service not found", http.StatusNotFound)
}
