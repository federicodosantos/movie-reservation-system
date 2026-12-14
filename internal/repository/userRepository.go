package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/federicodosantos/movieReservationSystem/internal/domain"
	model "github.com/federicodosantos/movieReservationSystem/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ()

type UserRepository struct {
	db *pgxpool.Pool
}

func NewUserRepository(db *pgxpool.Pool) *UserRepository {
	return &UserRepository{
		db: db,
	}
}

func (ur *UserRepository) CreateUser(ctx context.Context, user *domain.User) error {
	const query = `
	INSERT INTO users (name, email, password, role_id)
	VALUES ($1, $2, $3, $4)`

	res, err := ur.db.Exec(ctx, query, user.Name, user.Email, user.Password, user.RoleID)
	if err != nil {
		return fmt.Errorf("create user: %w", err)
	}

	rows := res.RowsAffected()

	if rows != 1 {
		return fmt.Errorf("create user: %w", domain.ErrUnexpectedRows)
	}

	return nil
}

func (ur *UserRepository) GetUser(ctx context.Context, email string) (*domain.User, error) {
	user := &model.User{}

	const query = `
	SELECT
		id,
		name,
		email,
	 	password,
		role_id,
	 	created_at,
		updated_at
	FROM users WHERE email = $1 LIMIT 1`

	if err := ur.db.
		QueryRow(ctx, query, email).
		Scan(
			&user.ID,
			&user.Name,
			&user.Email,
			&user.Password,
			&user.RoleID,
			&user.CreatedAt,
			&user.UpdatedAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("email/password not found: %w", domain.ErrNotFound)
		}
		return nil, fmt.Errorf("unexpected error: %w", err)
	}

	return user, nil
}

func (ur *UserRepository) CheckEmail(ctx context.Context, email string) (bool, error) {
	const query = `
	SELECT EXISTS(SELECT 1 FROM users WHERE email = $1)`

	var exists bool
	err := ur.db.QueryRow(ctx, query, email).Scan(&exists)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, fmt.Errorf("check email: %w", err)
		}
	}

	return exists, nil
}

func (ur *UserRepository) GetUserByID(ctx context.Context, userID int64) (*domain.User, error) {
	const query = `
	SELECT
		id,
		name,
		email,
	 	password,
		role_id,
	 	created_at,
		updated_at
	FROM users WHERE id = $1 LIMIT 1`

	user := &model.User{}

	if err := ur.db.
		QueryRow(ctx, query, userID).
		Scan(
			&user.ID,
			&user.Name,
			&user.Email,
			&user.Password,
			&user.RoleID,
			&user.CreatedAt,
			&user.UpdatedAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("email/password not found: %w", domain.ErrNotFound)
		}
		return nil, fmt.Errorf("unexpected error: %w", err)
	}

	return user, nil
}
