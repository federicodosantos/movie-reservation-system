package main

import (
	"context"
	"log"
	"log/slog"
	"os"
	"time"

	"github.com/federicodosantos/movieReservationSystem/db"
	"github.com/jackc/pgx/v5"
	"github.com/joho/godotenv"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	if err := godotenv.Load(); err != nil {
		logger.Error(".env file not found!", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()

	pool := db.DBConnection(ctx, logger)
	if pool == nil {
		log.Fatal("failed to connect to database")
	}
	defer pool.Close()

	tx, err := pool.Begin(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer tx.Rollback(ctx)

	if err := seedRoles(ctx, tx); err != nil {
		log.Fatal(err)
	}

	if err := tx.Commit(ctx); err != nil {
		log.Fatal(err)
	}

	logger.Info("Successfully run seed!")
}

func seedRoles(ctx context.Context, tx pgx.Tx) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO roles (id, name)
		VALUES
			(1, 'ADMIN'),
			(2, 'USER')
		ON CONFLICT (id) DO NOTHING
	`)

	return err
}
