package discovery

import (
	"api-gateway/internal/models"
	"time"
)

// DiscoveryService discovers and catalogs APIs from microservices
type DiscoveryService struct {
	userMgtURL string
	loggerURL  string
	services   []models.Service
}

func NewDiscoveryService(userMgtURL, loggerURL string) *DiscoveryService {
	ds := &DiscoveryService{
		userMgtURL: userMgtURL,
		loggerURL:  loggerURL,
		services:   make([]models.Service, 0),
	}
	
	// Discover services on initialization
	ds.discoverServices()
	
	return ds
}

// discoverServices discovers all available services and their endpoints
func (ds *DiscoveryService) discoverServices() {
	ds.services = []models.Service{
		ds.getServiceInfo("user-management", ds.userMgtURL),
		ds.getServiceInfo("logger-manager", ds.loggerURL),
	}
}

// getServiceInfo retrieves service information and endpoints
func (ds *DiscoveryService) getServiceInfo(name, url string) models.Service {
	service := models.Service{
		Name:        name,
		URL:         url,
		LastChecked: time.Now(),
		Endpoints:   ds.getEndpoints(name),
	}
	
	return service
}

// getEndpoints returns known endpoints for a service
func (ds *DiscoveryService) getEndpoints(serviceName string) []models.Endpoint {
	endpoints := make([]models.Endpoint, 0)
	
	switch serviceName {
	case "user-management":
		endpoints = []models.Endpoint{
			{
				ID:           "um-1",
				Service:      "user-management",
				Path:         "/api/v1/auth/login",
				Method:       "POST",
				Description:  "Authenticate user and get tokens",
				RequiresAuth: false,
				Tags:         []string{"auth", "user"},
			},
			{
				ID:           "um-2",
				Service:      "user-management",
				Path:         "/api/v1/auth/refresh",
				Method:       "POST",
				Description:  "Refresh JWT token",
				RequiresAuth: true,
				Tags:         []string{"auth"},
			},
			{
				ID:           "um-3",
				Service:      "user-management",
				Path:         "/api/v1/users",
				Method:       "GET",
				Description:  "List all users with pagination",
				RequiresAuth: true,
				Tags:         []string{"users"},
			},
			{
				ID:           "um-4",
				Service:      "user-management",
				Path:         "/api/v1/users",
				Method:       "POST",
				Description:  "Create a new user",
				RequiresAuth: true,
				Tags:         []string{"users"},
			},
			{
				ID:           "um-5",
				Service:      "user-management",
				Path:         "/api/v1/users/{id}",
				Method:       "GET",
				Description:  "Get user by ID",
				RequiresAuth: true,
				Tags:         []string{"users"},
			},
			{
				ID:           "um-6",
				Service:      "user-management",
				Path:         "/api/v1/users/{id}",
				Method:       "PUT",
				Description:  "Update user details",
				RequiresAuth: true,
				Tags:         []string{"users"},
			},
			{
				ID:           "um-7",
				Service:      "user-management",
				Path:         "/api/v1/users/{id}",
				Method:       "DELETE",
				Description:  "Delete user",
				RequiresAuth: true,
				Tags:         []string{"users"},
			},
			{
				ID:           "um-8",
				Service:      "user-management",
				Path:         "/api/v1/roles",
				Method:       "GET",
				Description:  "List all roles",
				RequiresAuth: true,
				Tags:         []string{"roles"},
			},
			{
				ID:           "um-9",
				Service:      "user-management",
				Path:         "/api/v1/roles",
				Method:       "POST",
				Description:  "Create a new role",
				RequiresAuth: true,
				Tags:         []string{"roles"},
			},
			{
				ID:           "um-10",
				Service:      "user-management",
				Path:         "/api/v1/security-policies",
				Method:       "GET",
				Description:  "List security policies",
				RequiresAuth: true,
				Tags:         []string{"security"},
			},
		}
	
	case "logger-manager":
		endpoints = []models.Endpoint{
			{
				ID:           "lm-1",
				Service:      "logger-manager",
				Path:         "/api/v1/log-configs",
				Method:       "GET",
				Description:  "List all log configurations",
				RequiresAuth: false,
				Tags:         []string{"logs", "config"},
			},
			{
				ID:           "lm-2",
				Service:      "logger-manager",
				Path:         "/api/v1/log-configs",
				Method:       "POST",
				Description:  "Create new log configuration",
				RequiresAuth: false,
				Tags:         []string{"logs", "config"},
			},
			{
				ID:           "lm-3",
				Service:      "logger-manager",
				Path:         "/api/v1/log-configs/{id}",
				Method:       "GET",
				Description:  "Get log config by ID",
				RequiresAuth: false,
				Tags:         []string{"logs", "config"},
			},
			{
				ID:           "lm-4",
				Service:      "logger-manager",
				Path:         "/api/v1/log-configs/{id}",
				Method:       "PUT",
				Description:  "Update log configuration",
				RequiresAuth: false,
				Tags:         []string{"logs", "config"},
			},
			{
				ID:           "lm-5",
				Service:      "logger-manager",
				Path:         "/api/v1/log-configs/{id}",
				Method:       "DELETE",
				Description:  "Delete log configuration",
				RequiresAuth: false,
				Tags:         []string{"logs", "config"},
			},
			{
				ID:           "lm-6",
				Service:      "logger-manager",
				Path:         "/api/v1/logs",
				Method:       "GET",
				Description:  "Query logs with filters",
				RequiresAuth: false,
				Tags:         []string{"logs", "query"},
			},
			{
				ID:           "lm-7",
				Service:      "logger-manager",
				Path:         "/api/v1/logs",
				Method:       "POST",
				Description:  "Ingest a log entry",
				RequiresAuth: false,
				Tags:         []string{"logs", "ingest"},
			},
			{
				ID:           "lm-8",
				Service:      "logger-manager",
				Path:         "/api/v1/services",
				Method:       "GET",
				Description:  "List all registered services",
				RequiresAuth: false,
				Tags:         []string{"services", "registry"},
			},
			{
				ID:           "lm-9",
				Service:      "logger-manager",
				Path:         "/api/v1/services",
				Method:       "POST",
				Description:  "Register a new service",
				RequiresAuth: false,
				Tags:         []string{"services", "registry"},
			},
			{
				ID:           "lm-10",
				Service:      "logger-manager",
				Path:         "/api/v1/collect",
				Method:       "POST",
				Description:  "Start a log collection job",
				RequiresAuth: false,
				Tags:         []string{"logs", "collection"},
			},
		}
	}
	
	return endpoints
}

// GetServices returns all discovered services
func (ds *DiscoveryService) GetServices() []models.Service {
	return ds.services
}

// GetService returns a specific service
func (ds *DiscoveryService) GetService(name string) *models.Service {
	for i := range ds.services {
		if ds.services[i].Name == name {
			return &ds.services[i]
		}
	}
	return nil
}
