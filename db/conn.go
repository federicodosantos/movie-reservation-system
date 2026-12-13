package db

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"

	_ "github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func DBConnection(ctx context.Context, log *slog.Logger) *pgxpool.Pool {
	username := os.Getenv("DB_USERNAME")
	password := os.Getenv("DB_PASSWORD")
	port := os.Getenv("DB_PORT")
	dbName := os.Getenv("DB_NAME")
	host := os.Getenv("DB_HOST")

	dsn := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=disable",
		username,
		password,
		host,
		port,
		dbName,
	)

	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		log.Error("error occur when build config from conn string", err)
		return nil
	}

	// config for min and max connection capacity
	config.MaxConns = 5
	config.MinConns = 2

	// config for connection lifecycle
	config.MaxConnLifetime = 1 * time.Hour
	config.MaxConnLifetimeJitter = 5 * time.Minute
	config.MaxConnIdleTime = 10 * time.Minute

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		log.Error("error when open postgre connection pool",
			"error message", err)
		return nil
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		log.Error("error occur when ping to database", err)
		os.Exit(1)
	}

	log.Info("DB Connected")
	return pool
}
