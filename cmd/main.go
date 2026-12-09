package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/federicodosantos/movieReservationSystem/db"
	"github.com/joho/godotenv"
)

/*
 * SIGINT: signal occur when the user presses Ctrl+C
 * SIGTERM: signal occur when the process is terminated (kill command)
 * SIGHUP: signal occur when the process is restarted (e.g. configuration change)
 */
func GracefulShutdown(server *http.Server, timeoutCtx context.Context, log *slog.Logger) {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)

	<-quit
	log.Info("Shutting down...")
	if err := server.Shutdown(timeoutCtx); err != nil {
		log.Info("error when shutdown server", "error", err)
	}
	log.Info("Server stopped")
}

func main() {
	logger := slog.New(slog.NewJSONHandler(
		os.Stdout, nil,
	))

	if err := godotenv.Load(".env"); err != nil {
		logger.Error("error when load env file", "error", err)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	db := db.DBConnection(logger)
	defer db.Close()

	timeoutCtx, cancel := context.WithTimeout(context.Background(), time.Second*1)
	defer cancel()

	mux := http.NewServeMux()

	server := http.Server{
		Addr:    fmt.Sprintf(":%s", port),
		Handler: mux,
	}

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	logger.Info("Server is running on ", "port", port)
	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Info("Error when listen and serve connection", "error", err)
		}
	}()

	GracefulShutdown(&server, timeoutCtx, logger)
}
