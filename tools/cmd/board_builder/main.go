package main

import (
	"log"
	"net/http"
	"os"
)

func main() {
	// Get the directory of the current file
	currentDir, err := os.Getwd()
	if err != nil {
		log.Fatalf("Failed to get current directory: %v", err)
	}

	// Serve files from the current directory
	fs := http.FileServer(http.Dir(currentDir))
	http.Handle("/", fs)

	// Start the server
	port := "8080"
	log.Printf("Serving files from %s on http://localhost:%s", currentDir, port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
