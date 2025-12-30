package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	// Create URLStore instance
	store := NewURLStore()

	// Create handler with the store
	handler := NewHandler(store)

	// Register routes
	http.HandleFunc("/shorten", handler.HandleShorten)
	http.HandleFunc("/", handler.HandleRedirect)

	// Start HTTP server on port 8080
	port := ":8080"
	fmt.Printf("URL Shortener server starting on http://localhost%s\n", port)
	fmt.Println("Endpoints:")
	fmt.Println("  POST /shorten - Create a short URL")
	fmt.Println("  GET  /{shortCode} - Redirect to original URL")
	
	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatal("Server failed to start:", err)
	}
}

