package auth

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type AuthService struct {
	userMgtURL string
	jwtSecret  string
	client     *http.Client
}

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type LoginResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"`
}

type apiResponse[T any] struct {
	Success bool `json:"success"`
	Data    T    `json:"data"`
}

type UserInfo struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Roles    []struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	} `json:"roles"`
}

type TokenSession struct {
	AccessToken  string
	RefreshToken string
	UserInfo     UserInfo
	ExpiresAt    time.Time
}

func NewAuthService(userMgtURL, jwtSecret string) *AuthService {
	return &AuthService{
		userMgtURL: userMgtURL,
		jwtSecret:  jwtSecret,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// Login authenticates a user and returns tokens
func (as *AuthService) Login(username, password string) (*TokenSession, error) {
	reqBody := LoginRequest{
		Username: username,
		Password: password,
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	resp, err := as.client.Post(
		fmt.Sprintf("%s/api/v1/auth/login", as.userMgtURL),
		"application/json",
		bytes.NewBuffer(body),
	)
	if err != nil {
		return nil, fmt.Errorf("login request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("login failed: %s", string(respBody))
	}

	var loginEnvelope apiResponse[LoginResponse]
	if err := json.NewDecoder(resp.Body).Decode(&loginEnvelope); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}
	loginResp := loginEnvelope.Data
	if !loginEnvelope.Success || loginResp.AccessToken == "" {
		return nil, fmt.Errorf("login response did not contain an access token")
	}

	// Get user info
	userInfo, err := as.GetUserInfo(loginResp.AccessToken)
	if err != nil {
		return nil, fmt.Errorf("failed to get user info: %w", err)
	}

	return &TokenSession{
		AccessToken:  loginResp.AccessToken,
		RefreshToken: loginResp.RefreshToken,
		UserInfo:     *userInfo,
		ExpiresAt:    time.Now().Add(time.Duration(loginResp.ExpiresIn) * time.Second),
	}, nil
}

// GetUserInfo retrieves user information using access token
func (as *AuthService) GetUserInfo(accessToken string) (*UserInfo, error) {
	req, err := http.NewRequest("GET", fmt.Sprintf("%s/api/v1/users/me", as.userMgtURL), nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", accessToken))
	req.Header.Set("Content-Type", "application/json")

	resp, err := as.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to get user info: %s", string(respBody))
	}

	var userEnvelope apiResponse[UserInfo]
	if err := json.NewDecoder(resp.Body).Decode(&userEnvelope); err != nil {
		return nil, fmt.Errorf("failed to decode user info: %w", err)
	}
	userInfo := userEnvelope.Data
	if !userEnvelope.Success || userInfo.ID == "" {
		return nil, fmt.Errorf("user info response did not contain a user")
	}

	return &userInfo, nil
}

// ValidateToken checks if a token is valid
func (as *AuthService) ValidateToken(token string) bool {
	_, err := as.GetUserInfo(token)
	return err == nil
}
