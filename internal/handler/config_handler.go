package handler

import (
	"encoding/json"
	"net/http"

	"api-gateway/internal/config"
)

type ConfigHandler struct {
	cfg *config.Config
}

func NewConfigHandler(cfg *config.Config) *ConfigHandler {
	return &ConfigHandler{cfg: cfg}
}

func (h *ConfigHandler) GetConfig(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"port":            h.cfg.Port,
		"user_mgt_url":    h.cfg.UserMgtURL,
		"logger_url":      h.cfg.LoggerURL,
		"template_dir":    h.cfg.TemplateDir,
		"allowed_origins": h.cfg.AllowedOrigins,
	})
}
