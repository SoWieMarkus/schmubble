package main

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"
)

func main() {
	// Get the directory of the current file
	currentDir, err := os.Getwd()
	if err != nil {
		slog.Error("Failed to get current directory", "err", err)
	}

	// Serve files from the current directory
	fs := http.FileServer(http.Dir(currentDir))
	http.Handle("/", fs)

	// Start the server
	port := "8080"
	slog.Info("Started board builder server", "url", fmt.Sprintf("http://localhost:%s", port))
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		slog.Error("Failed to start server", "err", err)
	}
}
