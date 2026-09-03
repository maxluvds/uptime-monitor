package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"new-uptime-monitor/internal/config"
	"new-uptime-monitor/internal/dispatcher"
	"new-uptime-monitor/internal/handler"
	"new-uptime-monitor/internal/repository"
	"new-uptime-monitor/internal/service"

	_ "github.com/lib/pq"
)

func main() {
	cfg := config.Load()
	fmt.Println("Config loaded")

	connStr := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		cfg.PostgresHost,
		cfg.PostgresPort,
		cfg.PostgresUser,
		cfg.PostgresPassword,
		cfg.PostgresDB,
	)

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("Database ping failed: %v", err)
	}
	fmt.Println("Connected to PostgreSQL")

	targetRepo := repository.NewTargetRepository(db)
	checkRepo := repository.NewCheckRepository(db)
	fmt.Println("Repositories created")

	targetService := service.NewTargetService(targetRepo)
	checkService := service.NewCheckService(targetRepo, checkRepo)
	fmt.Println("Services created")

	d := dispatcher.NewDispatcher(
		cfg.WorkerCount,
		targetRepo,
		checkService.Check,
	)

	ctx := context.Background()
	if err := d.Start(ctx); err != nil {
		log.Fatalf("Failed to start dispatcher: %v", err)
	}
	fmt.Printf("Dispatcher started with %d workers\n", cfg.WorkerCount)

	targetHandler := handler.NewTargetHandler(targetService, d)
	healthHandler := handler.NewHealthHandler()
	fmt.Println("Handlers created")

	mux := http.NewServeMux()

	mux.HandleFunc("POST /api/targets", targetHandler.CreateTarget)
	mux.HandleFunc("GET /api/targets", targetHandler.ListTargets)
	mux.HandleFunc("DELETE /api/targets", targetHandler.DeleteTarget)
	mux.HandleFunc("GET /health", healthHandler.Check)

	srv := &http.Server{
		Addr:         ":" + cfg.HTTPPort,
		Handler:      mux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		fmt.Printf("Server starting on http://localhost:%s\n", cfg.HTTPPort)
		fmt.Println("Available endpoints:")
		fmt.Println("   POST   /api/targets     - Create target")
		fmt.Println("   GET    /api/targets     - List targets")
		fmt.Println("   DELETE /api/targets?id= - Delete target")
		fmt.Println("   GET    /health          - Health check")
		fmt.Println()
		fmt.Println("Waiting for requests...")

		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	<-quit
	fmt.Println("\nShutting down gracefully...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		fmt.Printf("HTTP server shutdown error: %v\n", err)
	} else {
		fmt.Println("HTTP server stopped")
	}

	d.Stop()
	fmt.Println("Dispatcher stopped")

	if err := db.Close(); err != nil {
		fmt.Printf("Database close error: %v\n", err)
	} else {
		fmt.Println("Database closed")
	}

	fmt.Println("Server stopped gracefully")
}
