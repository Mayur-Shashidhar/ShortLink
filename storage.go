package main

import (
	"sync"
)

// URLStore provides in-memory storage for URL mappings
// It uses a map to store short code -> original URL mappings
// and a mutex for thread-safe concurrent access
type URLStore struct {
	mu   sync.RWMutex
	urls map[string]string
}

// NewURLStore creates and returns a new URLStore instance
func NewURLStore() *URLStore {
	return &URLStore{
		urls: make(map[string]string),
	}
}

// Save stores a mapping of short code to original URL
// Returns true if the save was successful, false if the short code already exists
func (s *URLStore) Save(short, original string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Check if short code already exists
	if _, exists := s.urls[short]; exists {
		return false
	}

	s.urls[short] = original
	return true
}

// Get retrieves the original URL for a given short code
// Returns the URL and true if found, empty string and false otherwise
func (s *URLStore) Get(short string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	url, exists := s.urls[short]
	return url, exists
}

