package api

import (
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"shrty/internal/config"
)

type Middleware struct {
	config     *config.Config
	rateLimits map[string]*rateLimitEntry
	mu         sync.RWMutex
}

type rateLimitEntry struct {
	count     int
	windowStart time.Time
}

func NewMiddleware(cfg *config.Config) *Middleware {
	m := &Middleware{
		config:     cfg,
		rateLimits: make(map[string]*rateLimitEntry),
	}

	go m.cleanupRateLimits()

	return m
}

func (m *Middleware) cleanupRateLimits() {
	ticker := time.NewTicker(5 * time.Minute)
	for range ticker.C {
		m.mu.Lock()
		now := time.Now()
		for ip, entry := range m.rateLimits {
			if now.Sub(entry.windowStart) > time.Minute {
				delete(m.rateLimits, ip)
			}
		}
		m.mu.Unlock()
	}
}

func (m *Middleware) Auth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			m.writeJSON(w, http.StatusUnauthorized, map[string]string{
				"error": "missing authorization header",
				"code":  "AUTH_REQUIRED",
			})
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			m.writeJSON(w, http.StatusUnauthorized, map[string]string{
				"error": "invalid authorization format",
				"code":  "INVALID_AUTH_FORMAT",
			})
			return
		}

		apiKey := parts[1]
		if !m.isValidAPIKey(apiKey) {
			log.Printf("[WARN] Invalid API key attempt from %s (key: ****%s)", m.getClientIP(r), maskAPIKey(apiKey))
			m.writeJSON(w, http.StatusUnauthorized, map[string]string{
				"error": "invalid api key",
				"code":  "INVALID_API_KEY",
			})
			return
		}

		log.Printf("[INFO] API request authenticated from %s (key: ****%s)", m.getClientIP(r), maskAPIKey(apiKey))

		next.ServeHTTP(w, r)
	})
}

func (m *Middleware) RateLimit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip := m.getClientIP(r)
		limit := m.config.Security.RateLimitPerMin

		if !m.checkRateLimit(ip, limit) {
			log.Printf("[WARN] Rate limit exceeded for %s", ip)
			w.Header().Set("Retry-After", "60")
			m.writeJSON(w, http.StatusTooManyRequests, map[string]string{
				"error": "rate limit exceeded",
				"code":  "RATE_LIMIT_EXCEEDED",
			})
			return
		}

		next.ServeHTTP(w, r)
	})
}

func (m *Middleware) Logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		wrapper := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}
		next.ServeHTTP(wrapper, r)

		log.Printf("[%s] %s %s - %d (%s)", m.getClientIP(r), r.Method, r.URL.Path, wrapper.statusCode, time.Since(start))
	})
}

func (m *Middleware) Authenticate(r *http.Request) bool {
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		return false
	}

	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
		return false
	}

	apiKey := parts[1]
	if !m.isValidAPIKey(apiKey) {
		log.Printf("[WARN] Invalid API key attempt from %s (key: ****%s)", m.getClientIP(r), maskAPIKey(apiKey))
		return false
	}

	log.Printf("[INFO] API request authenticated from %s (key: ****%s)", m.getClientIP(r), maskAPIKey(apiKey))
	return true
}

func (m *Middleware) Allow(r *http.Request) bool {
	ip := m.getClientIP(r)
	limit := m.config.Security.RateLimitPerMin
	return m.checkRateLimit(ip, limit)
}

func (m *Middleware) isValidAPIKey(key string) bool {
	for _, validKey := range m.config.Auth.APIKeys {
		if validKey == key {
			return true
		}
	}
	return false
}

func (m *Middleware) checkRateLimit(ip string, limit int) bool {
	m.mu.Lock()
	defer m.mu.Unlock()

	now := time.Now()
	entry, exists := m.rateLimits[ip]

	if !exists || now.Sub(entry.windowStart) > time.Minute {
		m.rateLimits[ip] = &rateLimitEntry{
			count:       1,
			windowStart: now,
		}
		return true
	}

	entry.count++
	return entry.count <= limit
}

func (m *Middleware) getClientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		parts := strings.Split(xff, ",")
		return strings.TrimSpace(parts[0])
	}
	if xri := r.Header.Get("X-Real-IP"); xri != "" {
		return xri
	}
	return r.RemoteAddr
}

func (m *Middleware) writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	fmt.Fprintf(w, `{"error":"%v"}`, data)
}

func maskAPIKey(key string) string {
	if len(key) <= 4 {
		return "****"
	}
	return key[len(key)-4:]
}

type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}
