package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/avukadin/goapi/internal/handlers" // Update to the correct path
	"github.com/avukadin/goapi/internal/tools"
	"github.com/go-chi/chi/v5"
	"github.com/joho/godotenv"
	logrus "github.com/sirupsen/logrus"
)

func main() {
	// Load configuration from .env
	err := godotenv.Load()
	if err != nil {
		logrus.Warn("Could not find .env file, using environment variables")
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080" // Set as default port
	}

	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "./storage/data.db" // Default db path
	}

	logrus.SetReportCaller(true) // Turns on

	// Create database once program starts
	db, err := tools.NewSQLiteDatabase("./storage/data.db")
	if err != nil {
		logrus.Fatalf("Could not initialize database: %s", err)
	}

	api := handlers.NewAPI(db)

	var r *chi.Mux = chi.NewRouter()

	// Passes API struc to handler setup
	handlers.Handler(r, api)

	fmt.Println("Starting GO API service on port " + port)
	fmt.Println(` --- GO API ---- `)

	// Server stuff - starting, shutting down, errors
	srv := &http.Server{
		Addr:    ":" + port, // Use port from configuration
		Handler: r,
	}

	serverErr := make(chan error, 1)
	go func() {
		logrus.Infof("Server listening on 127.0.0.1:%s", port)
		serverErr <- srv.ListenAndServe()
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-serverErr:
		if err != nil && err != http.ErrServerClosed {
			logrus.Fatalf("Server failed to start: %v", err)
		}
	case <-stop:
		logrus.Info("Shutting down server...")
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if err := srv.Shutdown(ctx); err != nil {
			logrus.Fatalf("Server shutdown failed: %v", err)
		}
		logrus.Info("Server stopped")
	}
}
