package main

import (
	"context"
	"encoding/gob"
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
		log.Error("failed to gracfully shutdown server", "err", err)
		server.Close()
	}
	log.Info("Server stopped")
}

func main() {
	gob.Register(handler.AuthSession{})

	if err := godotenv.Load(".env"); err != nil {
		slog.Warn("error when load env file", "error", err)
	}

	var slogHandler slog.Handler
	env := os.Getenv("APP_ENV")

	if env == "PRODUCTION" {
		slogHandler = slog.NewJSONHandler(
			os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo},
		)
	} else {
		slogHandler = slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug})
	}

	logger := slog.New(slogHandler)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	timeoutCtx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()

	pool, err := db.DBConnection(timeoutCtx)
	if err != nil {
		logger.Error("failed to connect to database", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	logger.Info("database connected")

	sessionManager := scs.New()
	// validity period configuration
	sessionManager.Lifetime = 24 * time.Hour
	sessionManager.IdleTimeout = 20 * time.Minute

	// cookie configuration
	sessionManager.Cookie.HttpOnly = true                 // to prevent JS in browser read cookie session(xss)
	sessionManager.Cookie.SameSite = http.SameSiteLaxMode // to prevent other site send malicious req(CSRF)

	sessionManager.Store = pgxstore.New(pool)

	mux := http.NewServeMux()

	server := http.Server{
		Addr:    fmt.Sprintf(":%s", port),
		Handler: sessionManager.LoadAndSave(mux), //LoadAndSave is middleware to use for load and save session data for current req
	}

	middleware := handler.NewMiddleware(sessionManager)

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	validator := validator.New(validator.WithRequiredStructEnabled())

	userRepository := repository.NewUserRepository(pool)
	movieRepository := repository.NewMovieRepository(pool)

	userUsecase := usecase.NewUserUsecase(userRepository)
	movieUsecase := usecase.NewMovieUsecase(movieRepository)

	userHandler := handler.NewHandler(sessionManager, userUsecase, validator)
	movieHandler := handler.NewMovieHandler(movieUsecase, validator)

	userHandler.UserRoutes(mux)
	movieHandler.MovieRoutes(mux, middleware)

	logger.Info("server started", "addr", ":"+port)
	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("Error when listen and serve connection", "err", err)
		}
	}()

	GracefulShutdown(&server, logger)
}
