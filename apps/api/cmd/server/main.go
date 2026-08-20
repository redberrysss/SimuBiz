package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/simubiz/api/internal/config"
	"github.com/simubiz/api/internal/database"
	"github.com/simubiz/api/internal/handlers"
)

func main() {
	cfg := config.Load()

	isSQLite := cfg.DatabaseURL == "" || cfg.DatabaseURL == "postgres://simubiz:simubiz_secret@localhost:5432/simubiz?sslmode=disable" || len(cfg.DatabaseURL) < 10
	if isSQLite {
		cfg.DatabaseURL = "simubiz.db"
	}

	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	if isSQLite {
		if err := database.InitSQLite(db); err != nil {
			log.Fatalf("Failed to initialize database schema: %v", err)
		}
		log.Println("Database schema initialized")

		if err := database.SeedDemoData(db); err != nil {
			log.Fatalf("Failed to seed demo data: %v", err)
		}
		log.Println("Demo data seeded")
	}

	cdb := database.NewCompatDB(db, isSQLite)

	router := handlers.NewRouter(cdb, cfg)

	srv := &http.Server{
		Addr:         fmt.Sprintf("%s:%s", cfg.APIHost, cfg.APIPort),
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Printf("SimuBiz API starting on %s", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited properly")
}
