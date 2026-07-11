package handler

import (
	"encoding/json"
	"net/http"

	"api-gateway/internal/auth"
	"api-gateway/internal/models"
)

type AuthHandler struct {
	authSvc *auth.AuthService
	sessions map[string]*auth.TokenSession // Simple in-memory session store
}

func NewAuthHandler(authSvc *auth.AuthService) *AuthHandler {
	return &AuthHandler{
		authSvc: authSvc,
		sessions: make(map[string]*auth.TokenSession),
	}
}

// Login handles user login
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	session, err := h.authSvc.Login(req.Username, req.Password)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}

	resp := models.SessionResponse{
		User: models.User{
			ID:       session.UserInfo.ID,
			Username: session.UserInfo.Username,
			Email:    session.UserInfo.Email,
		},
		AccessToken:  session.AccessToken,
		RefreshToken: session.RefreshToken,
		ExpiresAt:    session.ExpiresAt,
		ExpiresIn:    int(session.ExpiresAt.Sub(session.ExpiresAt).Seconds()),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// GetMe returns current user info
func (h *AuthHandler) GetMe(w http.ResponseWriter, r *http.Request) {
	token := r.Header.Get("Authorization")
	if token == "" {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	userInfo, err := h.authSvc.GetUserInfo(token[7:]) // Remove "Bearer " prefix
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(userInfo)
}

// Logout clears user session
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Logged out successfully"})
}
