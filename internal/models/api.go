package models

import "time"

// Endpoint represents an API endpoint
type Endpoint struct {
	ID           string            `json:"id"`
	Service      string            `json:"service"`
	Path         string            `json:"path"`
	Method       string            `json:"method"`
	Description  string            `json:"description,omitempty"`
	Params       map[string]string `json:"params,omitempty"`
	RequiresAuth bool              `json:"requires_auth"`
	Tags         []string          `json:"tags,omitempty"`
}

// Service represents a microservice
type Service struct {
	Name        string     `json:"name"`
	URL         string     `json:"url"`
	Health      string     `json:"health"`
	Endpoints   []Endpoint `json:"endpoints,omitempty"`
	LastChecked time.Time  `json:"last_checked"`
}

type Template struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Description string            `json:"description,omitempty"`
	Service     string            `json:"service"`
	Method      string            `json:"method"`
	Path        string            `json:"path"`
	QueryParams map[string]string `json:"query_params,omitempty"`
	Body        interface{}       `json:"body,omitempty"`
}

// APIRequest represents a request to execute
type APIRequest struct {
	Service     string            `json:"service"`
	Method      string            `json:"method"`
	Path        string            `json:"path"`
	Headers     map[string]string `json:"headers,omitempty"`
	QueryParams map[string]string `json:"query_params,omitempty"`
	Body        interface{}       `json:"body,omitempty"`
}

// APIResponse represents the response from an API call
type APIResponse struct {
	StatusCode int                 `json:"status_code"`
	Headers    map[string][]string `json:"headers"`
	Body       interface{}         `json:"body"`
	Duration   string              `json:"duration"`
	Timestamp  time.Time           `json:"timestamp"`
}

// RequestHistory represents a tracked API request
type RequestHistory struct {
	ID        string      `json:"id"`
	Request   APIRequest  `json:"request"`
	Response  APIResponse `json:"response"`
	CreatedAt time.Time   `json:"created_at"`
}
