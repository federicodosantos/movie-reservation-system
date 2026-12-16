package usecase

import (
	"context"
	"errors"
	"fmt"

	"github.com/federicodosantos/movieReservationSystem/internal/domain"
	"golang.org/x/crypto/bcrypt"
)

type IUserRepository interface {
	CreateUser(ctx context.Context, user *domain.User) error
	GetUser(ctx context.Context, email string) (*domain.User, error)
	CheckEmail(ctx context.Context, email string) (bool, error)
	GetUserByID(ctx context.Context, userID int64) (*domain.User, error)
}

type UserUsecase struct {
	ur IUserRepository
}

func NewUserUsecase(ur IUserRepository) *UserUsecase {
	return &UserUsecase{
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

type UserLoginResponse struct {
	UserID int64
	RoleID int
}

func (uc *UserUsecase) Register(ctx context.Context, req *UserRegisterInput) (*domain.User, error) {
	const userRoleID int = 2

	exists, err := uc.ur.CheckEmail(ctx, req.Email)
	if err != nil {
		return nil, err
	}

	if exists {
		return nil, domain.ErrEmailAlreadyExists
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	createdUser := &domain.User{
		Name:     req.Name,
		Email:    req.Email,
		Password: string(hashedPassword),
		RoleID:   userRoleID,
	}

	if err := uc.ur.CreateUser(ctx, createdUser); err != nil {
		return nil, err
	}

	return createdUser, nil
}

func (uc *UserUsecase) Login(ctx context.Context, req *UserLoginInput) (*UserLoginResponse, error) {
	user, err := uc.ur.GetUser(ctx, req.Email)
	if err != nil {
		return nil, err
	}

	if err := bcrypt.CompareHashAndPassword(
		[]byte(user.Password),
		[]byte(req.Password),
	); err != nil {
		return nil, fmt.Errorf("invalid email or password: %w", err)
	}

	return &UserLoginResponse{
		UserID: user.ID,
		RoleID: user.RoleID,
	}, nil
}

func (uc *UserUsecase) GetUserByID(ctx context.Context, userID int64) (*domain.User, error) {
	user, err := uc.ur.GetUserByID(ctx, userID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil, domain.ErrNotFound
		}
		return nil, fmt.Errorf("(usecase)error occur when get user by id: %w", err)
	}

	return user, nil
}
