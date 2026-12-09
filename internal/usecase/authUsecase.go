package usecase

import (
	"context"

	"github.com/federicodosantos/movieReservationSystem/internal/model"
	"github.com/federicodosantos/movieReservationSystem/internal/repository"
)

type AuthUsecase struct {
	ar *repository.AuthRepository
}

func NewAuthUsecase(ar *repository.AuthRepository) *AuthUsecase {
	return &AuthUsecase{
		ar: ar,
	}
}

func (au *AuthUsecase) Login(ctx context.Context, user *model.User) error {

	return nil
}
