package usecase

import (
	"context"
	"errors"
	"fmt"

	"github.com/federicodosantos/movieReservationSystem/internal/model"
	"golang.org/x/crypto/bcrypt"
)

var ErrEmailAlreadyExists = errors.New("email already exists")

type IUserRepository interface {
	CreateUser(ctx context.Context, user *model.User) error
	GetUser(ctx context.Context, email string) (*model.User, error)
	CheckEmail(ctx context.Context, email string) (bool, error)
}

type AuthUsecase struct {
	ur IUserRepository
}

func NewAuthUsecase(ur IUserRepository) *AuthUsecase {
	return &AuthUsecase{
		ur: ur,
	}
}

type UserRegisterInput struct {
	Name     string
	Email    string
	Password string
}

type UserLoginInput struct {
	Email    string
	Password string
}

func (au *AuthUsecase) Register(ctx context.Context, req *UserRegisterInput) (*model.User, error) {
	const userRoleID int = 2

	exists, err := au.ur.CheckEmail(ctx, req.Email)
	if err != nil {
		return nil, err
	}

	if exists {
		return nil, ErrEmailAlreadyExists
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	createdUser := &model.User{
		Name:     req.Name,
		Email:    req.Email,
		Password: string(hashedPassword),
		RoleID:   userRoleID,
	}

	if err := au.ur.CreateUser(ctx, createdUser); err != nil {
		return nil, err
	}

	return createdUser, nil
}

func (au *AuthUsecase) Login(ctx context.Context, req *UserLoginInput) (int64, error) {
	user, err := au.ur.GetUser(ctx, req.Email)
	if err != nil {
		return 0, err
	}

	if err := bcrypt.CompareHashAndPassword(
		[]byte(user.Password),
		[]byte(req.Password),
	); err != nil {
		return 0, fmt.Errorf("invalid email or password", err)
	}

	return user.ID, nil
}
