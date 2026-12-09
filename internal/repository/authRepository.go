package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/federicodosantos/movieReservationSystem/internal/model"
)

var (
	ErrEmailAlreadyExists = errors.New("email already exists")
	ErrUnexpectedRows     = errors.New("unexpected rows affected")
)

type AuthRepository struct {
	db *sql.DB
}

func NewAuthRepository(db *sql.DB) *AuthRepository {
	return &AuthRepository{
		db: db,
	}
}

func (ur *AuthRepository) CreateUser(ctx context.Context, user *model.User) error {
	const query = `INSERT INTO users (name, email) VALUES (?, ?)`

	res, err := ur.db.ExecContext(ctx, query, user.Name, user.Email)
	if err != nil {
		return fmt.Errorf("create user: %w", err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("create user affected rows: %w", err)
	}

	if rows != 1 {
		return fmt.Errorf("create user: %w", ErrUnexpectedRows)
	}

	return nil
}
