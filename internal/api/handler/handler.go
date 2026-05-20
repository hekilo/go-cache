package api

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"
)

type SetRequest struct {
	Expiration int64  `json:"ttl_ms"`
	Key        string `json:"key"`
	Value      any    `json:"value"`
}

type CacheService interface {
	Set(key string, value any, ttl time.Duration)
	Get(key string) (any, bool)
	Delete(key string)
}

type Handler struct {
	cache CacheService
}

func NewHandler(c CacheService) *Handler {
	return &Handler{
		cache: c,
	}
}

func (h *Handler) InitRoutes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/api/cache", h.Post)
	mux.HandleFunc("/api/cache/", h.Multiplexor)
	return mux
}

func (h *Handler) Multiplexor(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case "GET":
		h.Get(w, r)
	case "DELETE":
		h.Delete(w, r)
	default:
		writeJson(w, http.StatusMethodNotAllowed, "")
	}
}

func writeJson(w http.ResponseWriter, code int, info any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(info)
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	key := r.URL.Query().Get("key")
	key = strings.TrimSpace(key)
	if key == "" {
		writeJson(w, http.StatusMethodNotAllowed, "Invalid input")
		return
	}

	info, exists := h.cache.Get(key)
	if !exists {
		writeJson(w, http.StatusNotFound, "Not Found")
		return
	}

	writeJson(w, http.StatusOK, info)
}

func (h *Handler) Post(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		writeJson(w, http.StatusBadGateway, "")
		return
	}

	req := SetRequest{}
	err := json.NewDecoder(r.Body).Decode(&req)

	if err != nil {
		writeJson(w, http.StatusBadRequest, "Invalid input")
		return
	}

	h.cache.Set(req.Key, req.Value, time.Duration(req.Expiration)*time.Millisecond)
	writeJson(w, http.StatusAccepted, "Created")
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	key := r.URL.Query().Get("key")
	key = strings.TrimSpace(key)

	if key == "" {
		writeJson(w, http.StatusBadRequest, "Invalid input")
		return
	}

	h.cache.Delete(key)
	writeJson(w, http.StatusAccepted, "Deleted")
}
