package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"newspaperdistribution/internal/db"
	"newspaperdistribution/internal/handlers"
)

func main() {
	pool, err := db.Open()
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	server := &http.Server{
		Addr:              addr,
		Handler:           handlers.NewRouter(pool),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	log.Printf("HTTP server listening on %s", addr)
	log.Fatal(server.ListenAndServe())
}
