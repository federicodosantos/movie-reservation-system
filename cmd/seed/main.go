package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"os"
	"time"

	"github.com/federicodosantos/movieReservationSystem/db"
	"github.com/jackc/pgx/v5"
	"github.com/joho/godotenv"
	"golang.org/x/crypto/bcrypt"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	if err := godotenv.Load(); err != nil {
		logger.Error(".env file not found!", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()

	pool, err := db.DBConnection(ctx)
	if err != nil {
		logger.Error("failed to connect to database", "err", err)
		os.Exit(1)
	}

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

	if err := seedAdmin(ctx, tx); err != nil {
		log.Fatal(err)
	}

	if err := seedGenres(ctx, tx); err != nil {
		log.Fatal(err)
	}

	if err := seedMovies(ctx, tx); err != nil {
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

func seedAdmin(ctx context.Context, tx pgx.Tx) error {
	email := os.Getenv("ADMIN_EMAIL")
	if email == "" {
		return fmt.Errorf("ADMIN_EMAIL environment variable is required")
	}

	password := os.Getenv("ADMIN_PASSWORD")
	if password == "" {
		return fmt.Errorf("ADMIN_PASSWORD environment variable is required")
	}

	name := os.Getenv("ADMIN_NAME")
	if name == "" {
		name = "Administrator"
	}

	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return fmt.Errorf("failed to hash admin password: %w", err)
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO users (name, email, password, role_id)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (email) DO NOTHING
	`, name, email, string(hashedPassword), 1)

	return err
}

func seedGenres(ctx context.Context, tx pgx.Tx) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO genres (name)
		SELECT genre.name
		FROM (
			VALUES
				('Action'),
				('Adventure'),
				('Animation'),
				('Comedy'),
				('Crime'),
				('Drama'),
				('Fantasy'),
				('Horror'),
				('Romance'),
				('Science Fiction'),
				('Thriller')
		) AS genre(name)
		WHERE NOT EXISTS (
			SELECT 1
			FROM genres existing_genre
			WHERE existing_genre.name = genre.name
		)
	`)

	return err
}

func seedMovies(ctx context.Context, tx pgx.Tx) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO movies (name, slug, genre_id, price)
		SELECT
			movie.name,
			movie.slug,
			genre.id,
			movie.price
		FROM (
			VALUES
				(
					'Mad Max: Fury Road',
					'mad-max-fury-road',
					'Action',
					50000
				),
				(
					'Indiana Jones and the Raiders of the Lost Ark',
					'indiana-jones-and-the-raiders-of-the-lost-ark',
					'Adventure',
					50000
				),
				(
					'Spirited Away',
					'spirited-away',
					'Animation',
					45000
				),
				(
					'The Grand Budapest Hotel',
					'the-grand-budapest-hotel',
					'Comedy',
					45000
				),
				(
					'The Godfather',
					'the-godfather',
					'Crime',
					55000
				),
				(
					'Parasite',
					'parasite',
					'Drama',
					50000
				),
				(
					'The Lord of the Rings',
					'the-lord-of-the-rings',
					'Fantasy',
					55000
				),
				(
					'The Conjuring',
					'the-conjuring',
					'Horror',
					45000
				),
				(
					'Before Sunrise',
					'before-sunrise',
					'Romance',
					45000
				),
				(
					'Interstellar',
					'interstellar',
					'Science Fiction',
					55000
				),
				(
					'Se7en',
					'se7en',
					'Thriller',
					50000
				)
		) AS movie(name, slug, genre_name, price)
		INNER JOIN genres genre
			ON genre.name = movie.genre_name
		ON CONFLICT (slug) DO NOTHING
	`)

	return err
}
