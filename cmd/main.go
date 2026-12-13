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

	"github.com/alexedwards/scs/pgxstore"
	"github.com/alexedwards/scs/v2"
	"github.com/federicodosantos/movieReservationSystem/db"
	"github.com/federicodosantos/movieReservationSystem/internal/handler"
	"github.com/federicodosantos/movieReservationSystem/internal/repository"
	"github.com/federicodosantos/movieReservationSystem/internal/usecase"
	"github.com/go-playground/validator/v10"
	"github.com/joho/godotenv"
)

/*
 * SIGINT: signal occur when the user presses Ctrl+C
 * SIGTERM: signal occur when the process is terminated (kill command)
 * SIGHUP: signal occur when the process is restarted (e.g. configuration change)
 */
func GracefulShutdown(server *http.Server, log *slog.Logger) {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)

	<-quit

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	log.Info("Shutting down...")
	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Info("error when shutdown server", "error", err)
		server.Close()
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

	timeoutCtx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()

	db := db.DBConnection(timeoutCtx, logger)
	defer db.Close()

	sessionManager := scs.New()
	// validity period configuration
	sessionManager.Lifetime = 24 * time.Hour
	sessionManager.IdleTimeout = 20 * time.Minute

	// cookie configuration
	sessionManager.Cookie.HttpOnly = true                 // to prevent JS in browser read cookie session(xss)
	sessionManager.Cookie.SameSite = http.SameSiteLaxMode // to prevent other site send malicious req(CSRF)

	sessionManager.Store = pgxstore.New(db)

	mux := http.NewServeMux()

	server := http.Server{
		Addr:    fmt.Sprintf(":%s", port),
		Handler: sessionManager.LoadAndSave(mux), //LoadAndSave is middleware to use for load and save session data for current req
	}

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	validator := validator.New(validator.WithRequiredStructEnabled())

	userRepository := repository.NewUserRepository(db)
	userUsecase := usecase.NewAuthUsecase(userRepository)
	userHandler := handler.NewHandler(sessionManager, userUsecase, validator)

	userHandler.UserRoutes(mux)

	logger.Info("Server is running on ", "port", port)
	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Info("Error when listen and serve connection", "error", err)
		}
	}()

	GracefulShutdown(&server, logger)
}
