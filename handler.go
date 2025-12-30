package main

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

// ShortenRequest represents the JSON request body for the /shorten endpoint
type ShortenRequest struct {
	URL string `json:"url"`
}

// ShortenResponse represents the JSON response from the /shorten endpoint
type ShortenResponse struct {
	ShortURL string `json:"short_url"`
}

// Handler holds the URLStore instance for handling HTTP requests
type Handler struct {
	store *URLStore
}

// NewHandler creates a new Handler instance with the provided URLStore
func NewHandler(store *URLStore) *Handler {
	return &Handler{
		store: store,
	}
}

// HandleShorten handles POST /shorten requests
// Accepts JSON with "url" field, generates a short code, and returns the short URL
func (h *Handler) HandleShorten(w http.ResponseWriter, r *http.Request) {
	// Only allow POST method
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse JSON request body
	var req ShortenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Validate URL is not empty
	if req.URL == "" {
		http.Error(w, "URL is required", http.StatusBadRequest)
		return
	}

	// Validate URL format
	if !isValidURL(req.URL) {
		http.Error(w, "Invalid URL format", http.StatusBadRequest)
		return
	}

	// Generate unique short code
	shortCode := h.generateShortCode()
	
	// Ensure uniqueness (retry if collision occurs, though unlikely)
	maxRetries := 10
	for i := 0; i < maxRetries; i++ {
		if h.store.Save(shortCode, req.URL) {
			break
		}
		// If collision, generate new code
		shortCode = h.generateShortCode()
		if i == maxRetries-1 {
			http.Error(w, "Failed to generate unique short code", http.StatusInternalServerError)
			return
		}
	}

	// Build short URL
	shortURL := fmt.Sprintf("http://localhost:8080/%s", shortCode)

	// Return JSON response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	
	response := ShortenResponse{ShortURL: shortURL}
	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

// HandleRedirect handles GET /{shortCode} requests
// Looks up the original URL and redirects using HTTP 302
func (h *Handler) HandleRedirect(w http.ResponseWriter, r *http.Request) {
	// Only allow GET method
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Extract short code from path (remove leading slash)
	shortCode := strings.TrimPrefix(r.URL.Path, "/")
	
	// Validate short code is not empty
	if shortCode == "" {
		http.Error(w, "Short code is required", http.StatusBadRequest)
		return
	}

	// Look up original URL
	originalURL, exists := h.store.Get(shortCode)
	if !exists {
		http.Error(w, "Short URL not found", http.StatusNotFound)
		return
	}

	// Redirect to original URL with HTTP 302
	http.Redirect(w, r, originalURL, http.StatusFound)
}

// generateShortCode generates a random short code of 6-8 characters
// Uses crypto/rand for secure random generation with base62 characters (0-9, a-z, A-Z)
func (h *Handler) generateShortCode() string {
	const charset = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	const length = 7 // 7 characters for a good balance

	// Generate random bytes
	randomBytes := make([]byte, length)
	if _, err := rand.Read(randomBytes); err != nil {
		// Fallback to a simple approach if crypto/rand fails (shouldn't happen)
		// This ensures the function always returns a value
		for i := range randomBytes {
			randomBytes[i] = charset[i%len(charset)]
		}
	}

	// Convert random bytes to base62 characters
	code := make([]byte, length)
	for i := range code {
		code[i] = charset[randomBytes[i]%byte(len(charset))]
	}

	return string(code)
}

// isValidURL validates that a string is a valid URL format
func isValidURL(urlStr string) bool {
	parsed, err := url.Parse(urlStr)
	if err != nil {
		return false
	}
	
	// Check that scheme and host are present
	return parsed.Scheme != "" && parsed.Host != ""
}

