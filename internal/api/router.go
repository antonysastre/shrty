package api

import (
	"net/http"
	"strings"

	"shrty/internal/service"
)

type Router struct {
	mux        *http.ServeMux
	handler    *Handler
	middleware *Middleware
}

func NewRouter(svc *service.URLService, cfg *Config, mw *Middleware) *Router {
	handler := NewHandler(svc, cfg)
	return &Router{
		mux:        http.NewServeMux(),
		handler:    handler,
		middleware: mw,
	}
}

func (r *Router) Setup() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/up", r.handler.Health)
	mux.HandleFunc("/health", r.handler.Health)

	mux.HandleFunc("/api/v1/urls", r.handleListCreate)
	mux.HandleFunc("/api/v1/urls/", r.handleResourceOps)

	mux.HandleFunc("/", r.handler.Redirect)

	wrappedMux := r.middleware.Logging(mux)

	return wrappedMux
}

func (r *Router) handleListCreate(w http.ResponseWriter, req *http.Request) {
	if !r.middleware.Authenticate(req) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		http.Error(w, `{"error":"missing authorization header","code":"AUTH_REQUIRED"}`, http.StatusUnauthorized)
		return
	}

	if !r.middleware.Allow(req) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusTooManyRequests)
		http.Error(w, `{"error":"rate limit exceeded","code":"RATE_LIMIT_EXCEEDED"}`, http.StatusTooManyRequests)
		return
	}

	switch req.Method {
	case http.MethodPost:
		r.handler.CreateURL(w, req)
	case http.MethodGet:
		r.handler.ListURLs(w, req)
	default:
		r.handler.WriteError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Only GET and POST are allowed")
	}
}

func (r *Router) handleResourceOps(w http.ResponseWriter, req *http.Request) {
	if !r.middleware.Authenticate(req) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		http.Error(w, `{"error":"missing authorization header","code":"AUTH_REQUIRED"}`, http.StatusUnauthorized)
		return
	}

	if !r.middleware.Allow(req) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusTooManyRequests)
		http.Error(w, `{"error":"rate limit exceeded","code":"RATE_LIMIT_EXCEEDED"}`, http.StatusTooManyRequests)
		return
	}

	path := req.URL.Path
	if len(path) <= 14 {
		r.handler.WriteError(w, http.StatusNotFound, "NOT_FOUND", "Not found")
		return
	}

	afterPrefix := path[14:]

	if strings.HasSuffix(afterPrefix, "/stats") {
		r.handler.GetStats(w, req)
		return
	}

	switch req.Method {
	case http.MethodGet:
		r.handler.GetURL(w, req)
	case http.MethodPut:
		r.handler.UpdateURL(w, req)
	case http.MethodDelete:
		r.handler.DeleteURL(w, req)
	default:
		r.handler.WriteError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Only GET, PUT, DELETE are allowed")
	}
}
