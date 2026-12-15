package usecase

import (
	"context"
	"errors"
	"fmt"

	"github.com/federicodosantos/movieReservationSystem/internal/domain"
	"github.com/gosimple/slug"
)

type IMovieRepository interface {
	Create(ctx context.Context, movie *domain.Movie) error
	Update(ctx context.Context, movieID int64, in *domain.Movie) error
	Delete(ctx context.Context, movieID int64) error
	GetByID(ctx context.Context, movieID int64) (*domain.Movie, error)
	GetAll(ctx context.Context, maxLimit, offset int) ([]*domain.Movie, error)
}

type MovieUsecase struct {
	mr IMovieRepository
}

func NewMovieUsecase(mr IMovieRepository) *MovieUsecase {
	return &MovieUsecase{
		mr: mr,
	}
}

type UpdateMovieInput struct {
	Name    *string
	GenreID *int
	Price   *int
}

func (mu *MovieUsecase) Create(ctx context.Context, req *domain.Movie) error {
	slug := slug.Make(req.Name)
	req.Slug = slug

	if err := mu.mr.Create(ctx, req); err != nil {
		if errors.Is(err, domain.ErrSlugTaken) {
			return fmt.Errorf("failed to create movie: %w", err)
		}
		return err
	}

	return nil
}

func (mu *MovieUsecase) Update(ctx context.Context, movieID int64, req UpdateMovieInput) error {
	movie, err := mu.mr.GetByID(ctx, movieID)
	if err != nil {
		return fmt.Errorf("failed to get movie by id: %w", err)
	}

	if req.Name != nil {
		movie.Name = *req.Name
		movie.Slug = slug.Make(movie.Name)
	}

	if req.GenreID != nil {
		movie.GenreID = *req.GenreID
	}
	if req.Price != nil {
		movie.Price = *req.Price
	}

	if err := mu.mr.Update(ctx, movieID, movie); err != nil {
		return fmt.Errorf("failed to update movie: %w", err)
	}

	return nil
}

func (mu *MovieUsecase) Delete(ctx context.Context, movieID int64) error {
	if err := mu.mr.Delete(ctx, movieID); err != nil {
		return fmt.Errorf("failed to delete movie: %w", err)
	}
	return nil
}

func (mu *MovieUsecase) GetByID(ctx context.Context, movieID int64) (*domain.Movie, error) {
	movie, err := mu.mr.GetByID(ctx, movieID)
	if err != nil {
		return nil, fmt.Errorf("failed to get movie by id: %w", err)
	}

	return movie, nil
}

func (mu *MovieUsecase) GetAll(ctx context.Context, page int) ([]*domain.Movie, error) {
	const maxLimit = 10

	if page < 1 {
		page = 1
	}

	offset := (page - 1) * maxLimit

	movies, err := mu.mr.GetAll(ctx, maxLimit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get all movies: %w", err)
	}

	return movies, nil
}
