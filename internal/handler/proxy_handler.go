package handler

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"api-gateway/internal/auth"
	"api-gateway/internal/models"
)

type ProxyHandler struct {
	authSvc    *auth.AuthService
	userMgtURL string
	loggerURL  string
	client     *http.Client
	history    []models.RequestHistory
}

func NewProxyHandler(authSvc *auth.AuthService, userMgtURL, loggerURL string) *ProxyHandler {
	return &ProxyHandler{
		authSvc:    authSvc,
		userMgtURL: userMgtURL,
		loggerURL:  loggerURL,
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
		history: make([]models.RequestHistory, 0),
	}
}

// ExecuteRequest executes an API request to a target service
func (h *ProxyHandler) ExecuteRequest(w http.ResponseWriter, r *http.Request) {
	var apiReq models.APIRequest

	if err := json.NewDecoder(r.Body).Decode(&apiReq); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	// Validate authorization header
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Build target URL
	var targetURL string
	switch apiReq.Service {
	case "user-management":
		targetURL = h.userMgtURL
	case "logger-manager":
		targetURL = h.loggerURL
	default:
		http.Error(w, "Unknown service", http.StatusBadRequest)
		return
	}

	targetURL = fmt.Sprintf("%s%s", targetURL, apiReq.Path)

	// Create request to target service
	req, err := http.NewRequest(apiReq.Method, targetURL, nil)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to create request: %v", err), http.StatusInternalServerError)
		return
	}

	// Copy headers
	req.Header.Set("Authorization", authHeader)
	req.Header.Set("Content-Type", "application/json")
	for key, value := range apiReq.Headers {
		if key == "Authorization" || key == "Content-Type" {
			continue
		}
		req.Header.Set(key, value)
	}

	// Add query parameters
	q := req.URL.Query()
	for k, v := range apiReq.QueryParams {
		q.Add(k, v)
	}
	req.URL.RawQuery = q.Encode()

	// Add body if needed
	if apiReq.Body != nil {
		bodyBytes, _ := json.Marshal(apiReq.Body)
		req.Body = io.NopCloser(bytes.NewReader(bodyBytes))
	}

	// Execute request
	start := time.Now()
	resp, err := h.client.Do(req)
	if err != nil {
		http.Error(w, fmt.Sprintf("Request failed: %v", err), http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()

	duration := time.Since(start)

	// Read response body
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		http.Error(w, "Failed to read response", http.StatusInternalServerError)
		return
	}

	// Parse response as JSON if possible
	var respData interface{}
	_ = json.Unmarshal(respBody, &respData)

	// Build response
	apiResp := models.APIResponse{
		StatusCode: resp.StatusCode,
		Headers:    resp.Header,
		Body:       respData,
		Duration:   duration.String(),
		Timestamp:  time.Now(),
	}

	// Store in history
	histEntry := models.RequestHistory{
		ID:        fmt.Sprintf("%d", len(h.history)+1),
		Request:   apiReq,
		Response:  apiResp,
		CreatedAt: time.Now(),
	}
	h.history = append([]models.RequestHistory{histEntry}, h.history...)
	if len(h.history) > 100 {
		h.history = h.history[:100]
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(apiResp)
}

// GetHistory returns request history
func (h *ProxyHandler) GetHistory(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"history": h.history,
		"count":   len(h.history),
	})
}
