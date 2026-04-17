package api

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"

	"shrty/internal/model"
	"shrty/internal/service"
)

type Handler struct {
	service *service.URLService
	config  *Config
}

type Config struct {
	BaseURL string
}

func NewHandler(svc *service.URLService, cfg *Config) *Handler {
	return &Handler{
		service: svc,
		config:  cfg,
	}
}

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func (h *Handler) Redirect(w http.ResponseWriter, r *http.Request) {
	shortCode := strings.TrimPrefix(r.URL.Path, "/")
	if shortCode == "" {
		http.NotFound(w, r)
		return
	}

	url, err := h.service.GetURL(shortCode)
	if err != nil {
		if errors.Is(err, service.ErrURLNotFound) || errors.Is(err, service.ErrInvalidShortCode) {
			http.NotFound(w, r)
			return
		}
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	if err := h.service.IncrementClick(shortCode); err != nil {
		log.Printf("[ERROR] Failed to increment click count: %v", err)
	}

	w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate, private")
	w.Header().Set("Pragma", "no-cache")
	w.Header().Set("Expires", "0")
	http.Redirect(w, r, url.LongURL, http.StatusMovedPermanently)
}

func (h *Handler) CreateURL(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		h.WriteError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Only POST is allowed")
		return
	}

	var req model.CreateURLRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.WriteError(w, http.StatusBadRequest, "INVALID_JSON", "Invalid JSON body")
		return
	}

	url, err := h.service.CreateURL(&req)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	shortURL := h.buildShortURL(url.ShortCode)
	w.Header().Set("Location", shortURL)
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"short_code": url.ShortCode,
		"short_url":  shortURL,
		"long_url":   url.LongURL,
		"created_at": url.CreatedAt,
	})
}

func (h *Handler) ListURLs(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		h.WriteError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Only GET is allowed")
		return
	}

	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}
	pageSize, _ := strconv.Atoi(r.URL.Query().Get("page_size"))
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	result, err := h.service.ListURLs(page, pageSize)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

func (h *Handler) GetURL(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		h.WriteError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Only GET is allowed")
		return
	}

	shortCode := strings.TrimPrefix(r.URL.Path, "/api/v1/urls/")
	shortCode = strings.TrimSuffix(shortCode, "/"+shortCode)

	url, err := h.service.GetURL(shortCode)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(url)
}

func (h *Handler) UpdateURL(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		h.WriteError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Only PUT is allowed")
		return
	}

	pathParts := strings.Split(strings.TrimPrefix(r.URL.Path, "/api/v1/urls/"), "/")
	shortCode := pathParts[0]

	var req model.UpdateURLRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.WriteError(w, http.StatusBadRequest, "INVALID_JSON", "Invalid JSON body")
		return
	}

	url, err := h.service.UpdateURL(shortCode, &req)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(url)
}

func (h *Handler) DeleteURL(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		h.WriteError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Only DELETE is allowed")
		return
	}

	pathParts := strings.Split(strings.TrimPrefix(r.URL.Path, "/api/v1/urls/"), "/")
	shortCode := pathParts[0]

	if err := h.service.DeleteURL(shortCode); err != nil {
		h.handleServiceError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(model.SuccessResponse{Message: "URL deleted successfully"})
}

func (h *Handler) GetStats(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		h.WriteError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Only GET is allowed")
		return
	}

	path := strings.TrimSuffix(r.URL.Path, "/")
	pathParts := strings.Split(path, "/")
	if len(pathParts) < 4 {
		h.WriteError(w, http.StatusBadRequest, "INVALID_PATH", "Invalid path")
		return
	}
	shortCode := pathParts[len(pathParts)-2]

	stats, err := h.service.GetStats(shortCode)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}

func (h *Handler) handleServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrInvalidURL):
		h.WriteError(w, http.StatusBadRequest, "INVALID_URL", err.Error())
	case errors.Is(err, service.ErrURLTooLong):
		h.WriteError(w, http.StatusBadRequest, "URL_TOO_LONG", err.Error())
	case errors.Is(err, service.ErrInvalidProtocol):
		h.WriteError(w, http.StatusBadRequest, "INVALID_PROTOCOL", err.Error())
	case errors.Is(err, service.ErrPrivateIP):
		h.WriteError(w, http.StatusBadRequest, "PRIVATE_IP_BLOCKED", err.Error())
	case errors.Is(err, service.ErrReservedPath):
		h.WriteError(w, http.StatusConflict, "RESERVED_PATH", err.Error())
	case errors.Is(err, service.ErrInvalidShortCode):
		h.WriteError(w, http.StatusBadRequest, "INVALID_SHORT_CODE", err.Error())
	case errors.Is(err, service.ErrURLNotFound):
		h.WriteError(w, http.StatusNotFound, "NOT_FOUND", "URL not found")
	default:
		h.WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "An internal error occurred")
	}
}

func (h *Handler) WriteError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(model.ErrorResponse{
		Error:   message,
		Code:    code,
		Details: "",
	})
}

func (h *Handler) buildShortURL(shortCode string) string {
	baseURL := h.config.BaseURL
	if baseURL == "" {
		baseURL = "http://localhost:8080"
	}
	return strings.TrimSuffix(baseURL, "/") + "/" + shortCode
}
