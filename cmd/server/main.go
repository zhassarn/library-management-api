package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"library-management-api/internal/config"
	"library-management-api/internal/database"
	"library-management-api/internal/router"
	"library-management-api/internal/services"
)

func main() {
	if err := config.LoadDotEnv(".env"); err != nil {
		log.Fatalf(".env оқу қатесі: %v", err)
	}
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("конфигурация қатесі: %v", err)
	}

	db, err := database.Open(cfg.DB)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := database.WaitForConnection(db); err != nil {
		log.Printf("ЕСКЕРТУ: PostgreSQL-ге қосылу мүмкін болмады (%s:%s/%s): %v", cfg.DB.Host, cfg.DB.Port, cfg.DB.Name, err)
	} else {
		log.Printf("PostgreSQL-ге қосылды: %s:%s/%s", cfg.DB.Host, cfg.DB.Port, cfg.DB.Name)
		if cfg.AutoMigrate {
			if err := database.Migrate(db, cfg.MigrationsDir); err != nil {
				log.Fatalf("миграция қатесі: %v", err)
			}
		}
	}

	tokens := services.NewTokenManager(cfg.JWTSecret, cfg.JWTTTL)
	server := &http.Server{
		Addr:              ":" + cfg.ServerPort,
		Handler:           router.New(db, tokens),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		log.Printf("Library Management API іске қосылды: http://localhost:%s", cfg.ServerPort)
		log.Printf("Swagger UI: http://localhost:%s/swagger/", cfg.ServerPort)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		log.Printf("серверді тоқтату қатесі: %v", err)
	}
	log.Println("сервер тоқтатылды")
}
