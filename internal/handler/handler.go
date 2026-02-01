package handler

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"url_shortener/internal/model"
	"url_shortener/internal/service"
)

type Handler struct {
	service service.URLService
	baseURL string
}

func NewHandler(service service.URLService, baseURL string) *Handler {
	return &Handler{
		service: service,
		baseURL: baseURL,
	}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /", h.ServeIndex)
	mux.HandleFunc("POST /shorten", h.Shorten)
	mux.HandleFunc("GET /{shortCode}", h.Redirect)
}

func (h *Handler) Shorten(w http.ResponseWriter, r *http.Request) {
	log.Printf("Shorten: Received request to shorten URL")
	var req model.CreateURLRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("Shorten: Invalid request body - %v", err)
		h.writeError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	log.Printf("Shorten: Processing URL - %s", req.OriginalURL)
	url, err := h.service.Shorten(r.Context(), req.OriginalURL)
	if err != nil {
		log.Printf("Shorten: Failed to shorten URL - %v", err)
		h.writeError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to shorten URL: %v", err))
		return
	}

	shortURL := fmt.Sprintf("%s/%s", h.baseURL, url.ShortCode)
	log.Printf("Shorten: Created short URL %s -> %s", shortURL, url.OriginalURL)
	resp := model.CreateURLResponse{ShortURL: shortURL}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(resp)
}

func (h *Handler) Redirect(w http.ResponseWriter, r *http.Request) {
	shortCode := r.PathValue("shortCode")
	log.Printf("Redirect: Looking up shortCode - %s", shortCode)

	url, err := h.service.GetOriginalURL(r.Context(), shortCode)
	if err != nil {
		log.Printf("Redirect: URL not found for shortCode - %s", shortCode)
		h.writeError(w, http.StatusNotFound, "URL not found")
		return
	}

	log.Printf("Redirect: Redirecting %s -> %s", shortCode, url.OriginalURL)
	http.Redirect(w, r, url.OriginalURL, http.StatusMovedPermanently)
}

func (h *Handler) ServeIndex(w http.ResponseWriter, r *http.Request) {
	log.Printf("ServeIndex: Serving index.html")
	http.ServeFile(w, r, "ui/index.html")
}

func (h *Handler) writeError(w http.ResponseWriter, status int, message string) {
	log.Printf("Error response: %d - %s", status, message)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(model.ErrorResponse{Error: message})
}
