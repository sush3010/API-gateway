package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"api-gateway/internal/models"

	"github.com/gorilla/mux"
)

type TemplateHandler struct {
	templates map[string]models.Template
}

func NewTemplateHandler(templateDir string) (*TemplateHandler, error) {
	templates, err := loadTemplates(templateDir)
	if err != nil {
		return nil, err
	}

	return &TemplateHandler{templates: templates}, nil
}

func loadTemplates(templateDir string) (map[string]models.Template, error) {
	templates := make(map[string]models.Template)

	entries, err := os.ReadDir(templateDir)
	if err != nil {
		return nil, fmt.Errorf("failed to read template directory %s: %w", templateDir, err)
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		ext := strings.ToLower(filepath.Ext(entry.Name()))
		if ext != ".json" {
			continue
		}

		filePath := filepath.Join(templateDir, entry.Name())
		data, err := os.ReadFile(filePath)
		if err != nil {
			return nil, fmt.Errorf("failed to read template file %s: %w", filePath, err)
		}

		var tmpl models.Template
		if err := json.Unmarshal(data, &tmpl); err != nil {
			return nil, fmt.Errorf("failed to parse template file %s: %w", filePath, err)
		}

		if tmpl.ID == "" {
			tmpl.ID = strings.TrimSuffix(entry.Name(), ext)
		}
		if tmpl.Name == "" {
			tmpl.Name = tmpl.ID
		}

		templates[tmpl.ID] = tmpl
	}

	return templates, nil
}

// ListTemplates returns all available templates
func (h *TemplateHandler) ListTemplates(w http.ResponseWriter, r *http.Request) {
	templates := make([]models.Template, 0, len(h.templates))
	for _, tmpl := range h.templates {
		templates = append(templates, tmpl)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"templates": templates,
		"count":     len(templates),
	})
}

// GetTemplate returns a specific template
func (h *TemplateHandler) GetTemplate(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	templateID := vars["templateId"]

	if tmpl, ok := h.templates[templateID]; ok {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(tmpl)
		return
	}

	http.Error(w, "Template not found", http.StatusNotFound)
}
