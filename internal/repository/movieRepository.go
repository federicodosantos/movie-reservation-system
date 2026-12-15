package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/federicodosantos/movieReservationSystem/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type MovieRepository struct {
	pool *pgxpool.Pool
}

func NewMovieRepository(pool *pgxpool.Pool) *MovieRepository {
	return &MovieRepository{
		pool: pool,
	}
}

func (mr *MovieRepository) Create(ctx context.Context, movie *domain.Movie) error {
	const query = `
	INSERT INTO movies (name, slug, genre_id, price)
	VALUES ($1, $2, $3, $4)`

	res, err := mr.pool.Exec(ctx, query, movie.Name, movie.Slug, movie.GenreID, movie.Price)

	var pgErr *pgconn.PgError
	if err != nil {
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return fmt.Errorf("failed to insert movie %s: %w", movie.Name, err)
		}
		return fmt.Errorf("failed to insert movie %s: %w", movie.Name, err)
	}

	if res.RowsAffected() != 1 {
		return fmt.Errorf("create movie: %w", domain.ErrUnexpectedRows)
	}

	return nil
}

func (mr *MovieRepository) Update(ctx context.Context, movieID int64, in *domain.Movie) error {
	const updateQuery = `
	UPDATE movies
	SET
		name = COALESCE(@name, name),
		slug = COALESCE(@slug, slug),
		genre_id = COALESCE(@genre_id, genre_id),
		price = COALESCE(@price, price),
		updated_at = NOW()
	WHERE id = @id`

	args := pgx.NamedArgs{
		"id":       movieID,
		"name":     in.Name,
		"slug":     in.Slug,
		"genre_id": in.GenreID,
		"price":    in.Price,
	}

	res, err := mr.pool.Exec(ctx, updateQuery, args)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return fmt.Errorf("failed to update movie %s: %w", in.Name, domain.ErrSlugTaken)
		}
		return fmt.Errorf("failed to update movie %s: %w", in.Name, err)
	}

	switch res.RowsAffected() {
	case 0:
		return fmt.Errorf("failed to update movie: %w", domain.ErrNotFound)
	case 1:
		return nil
	default:
		return fmt.Errorf("failed to update movie: %w", domain.ErrUnexpectedRows)
	}
}

func (mr *MovieRepository) Delete(ctx context.Context, movieID int64) error {
	const query = `
	DELETE FROM movies
	WHERE id = $1`

	res, err := mr.pool.Exec(ctx, query, movieID)
	if err != nil {
		return fmt.Errorf("failed to delete movie: %w", err)
	}

	switch res.RowsAffected() {
	case 0:
		return fmt.Errorf("failed to delete movie: %w", domain.ErrNotFound)
	case 1:
		return nil
	default:
		return fmt.Errorf("failed to delete movie: %w", domain.ErrUnexpectedRows)
	}
}

func (mr *MovieRepository) GetByID(ctx context.Context, movieID int64) (*domain.Movie, error) {
	const query = `
	SELECT
		m.id,
		m.name,
		m.slug,
		m.genre_id,
		g.name as genre_name,
		m.price,
		m.created_at,
		m.updated_at
	FROM movies AS m
	JOIN genres AS g ON g.id = m.genre_id
	WHERE m.id = $1 LIMIT 1`

	movie := &domain.Movie{}

	if err := mr.pool.
		QueryRow(ctx, query, movieID).
		Scan(
			&movie.ID,
			&movie.Name,
			&movie.Slug,
			&movie.GenreID,
			&movie.GenreName,
			&movie.Price,
			&movie.CreatedAt,
			&movie.UpdatedAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("failed to find movie: %w", domain.ErrNotFound)
		}
		return nil, fmt.Errorf("failed to find movie: %w", err)
	}

	return movie, nil
}

func (mr *MovieRepository) GetAll(ctx context.Context, limit, offset int) ([]*domain.Movie, error) {
	const query = `
	SELECT
		m.id,
		m.name,
		m.slug,
		m.genre_id,
		g.name as genre_name,
		m.price,
		m.created_at,
		m.updated_at
	FROM movies AS m
	JOIN genres AS g ON g.id = m.genre_id
	ORDER BY m.created_at DESC, m.id DESC
	LIMIT $1 OFFSET $2`

	rows, err := mr.pool.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get all data: %w", err)
	}
	// CollectRows: get all rows and close rows
	movies, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[domain.Movie])
	if err != nil {
		return nil, fmt.Errorf("failed to get all movies: %w", err)
	}
	return movies, nil
}
