package main

import (
	"log"
	"net/http"
	"time"

	"library-management-api/internal/router"
	"library-management-api/internal/storage"
)

const serverAddr = ":8080"

func main() {
	store := storage.NewMemoryStorage()
	storage.Seed(store)

	server := &http.Server{
		Addr:              serverAddr,
		Handler:           router.New(store),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
	}

	log.Printf("Library Management API іске қосылды: http://localhost%s", serverAddr)
	log.Printf("Swagger UI: http://localhost%s/swagger/", serverAddr)
	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
