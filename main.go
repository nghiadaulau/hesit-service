package main

import (
	"flag"
	"fmt"
	"hesit-service/api"
	"hesit-service/service"
	"log"
	"net/http"
	"os"
)

func main() {
	var (
		port    = flag.String("port", "8080", "Server port")
		dataDir = flag.String("data-dir", "./data", "Data directory for pattern storage")
	)
	flag.Parse()
	
	// Create service
	svc, err := service.NewService(*dataDir)
	if err != nil {
		log.Fatalf("Failed to initialize service: %v", err)
	}
	
	// Create API handler
	handler := api.NewHandler(svc)
	
	// Setup routes
	mux := http.NewServeMux()
	mux.HandleFunc("/api/predict", handler.Predict)
	mux.HandleFunc("/api/update", handler.Update)
	mux.HandleFunc("/api/stats", handler.Stats)
	mux.HandleFunc("/health", handler.Health)
	
	// Start server
	addr := fmt.Sprintf(":%s", *port)
	log.Printf("Starting server on %s", addr)
	log.Printf("API endpoints:")
	log.Printf("  POST /api/predict - Get predictions for partial pattern")
	log.Printf("  POST /api/update  - Update pattern frequency")
	log.Printf("  GET  /api/stats   - Get service statistics")
	log.Printf("  GET  /health      - Health check")
	
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("Server failed: %v", err)
		os.Exit(1)
	}
}
