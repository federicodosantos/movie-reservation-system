package handler

import (
	"context"
	"encoding/json/v2"
	"errors"
	"net/http"
	"time"

	"github.com/alexedwards/scs/v2"
	"github.com/federicodosantos/movieReservationSystem/internal/model"
	"github.com/federicodosantos/movieReservationSystem/internal/usecase"
	"github.com/go-playground/validator/v10"
)

type IUserUsecase interface {
	Register(ctx context.Context, req *usecase.UserRegisterInput) (*model.User, error)
	Login(ctx context.Context, req *usecase.UserLoginInput) (int64, error)
}

type UserHandler struct {
	session  *scs.SessionManager
	uc       IUserUsecase
	validate *validator.Validate
}

func NewHandler(session *scs.SessionManager, uc IUserUsecase, v *validator.Validate) *UserHandler {
	return &UserHandler{
		session:  session,
		uc:       uc,
		validate: v,
	}
}

type RegisterRequest struct {
	Name     string `json:"name" validate:"required,min=2,max=100"`
	Email    string `json:"email" validate:"required,email,max=50"`
	Password string `json:"password" validate:"required,min=8"`
}

func (rr RegisterRequest) validate(v *validator.Validate) error {
	return v.Struct(rr)
}

type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

func (lr LoginRequest) validate(v *validator.Validate) error {
	return v.Struct(lr)
}

type UserResponse struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	RoleID    int       `json:"role_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (uh *UserHandler) validateRequest(req any) error {
	return uh.validate.Struct(req)
}

func (uh *UserHandler) UserRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /register", func(w http.ResponseWriter, r *http.Request) {
		uh.Register(w, r)
	})

	mux.HandleFunc("POST /login", func(w http.ResponseWriter, r *http.Request) {
		uh.Login(w, r)
	})
}

func (uh *UserHandler) Register(w http.ResponseWriter, r *http.Request) {
	// limit the size of request body only 1 mb
	// 1<<20 is bitwise left shift operation that shift the binary digit 1 20 position to the left
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	var req RegisterRequest
	// this code do decode json and then deserialization/unmarshal to struct
	if err := json.UnmarshalRead(r.Body, &req, json.RejectUnknownMembers(true)); err != nil {
		writeError(w, http.StatusBadRequest, ErrorResponse{
			Error: APIError{
				Code:    "INVALID_REQ_BODY",
				Message: "invalid request body",
			},
		})
		return
	}

	if err := req.validate(uh.validate); err != nil {
		writeValidationError(w, req, err)
		return
	}

	ctx := r.Context()

	user, err := uh.uc.Register(ctx, &usecase.UserRegisterInput{
		Name:     req.Name,
		Email:    req.Email,
		Password: req.Password,
	})

	if err != nil {
		if errors.Is(err, usecase.ErrEmailAlreadyExists) {
			writeError(w, http.StatusConflict, ErrorResponse{
				Error: APIError{
					Code:    "EMAIL_EXISTS",
					Message: "email already exists",
				},
			})
			return
		}
		writeError(w, http.StatusInternalServerError, ErrorResponse{
			Error: APIError{
				Code:    "INTERNAL_SERVER_ERROR",
				Message: err.Error(),
			},
		})
		return
	}

	writeSuccess(w, http.StatusCreated, SuccessResponse{
		Data: UserResponse{
			ID:        user.ID,
			Name:      user.Name,
			Email:     user.Email,
			RoleID:    user.RoleID,
			CreatedAt: user.CreatedAt,
			UpdatedAt: user.UpdatedAt,
		},
	})
}

func (uh *UserHandler) Login(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	var req LoginRequest
	if err := json.UnmarshalRead(
		r.Body,
		&req,
		json.RejectUnknownMembers(true)); err != nil {
		writeError(w, http.StatusBadRequest, ErrorResponse{
			Error: APIError{
				Code:    "INVALID_REQ_BODY",
				Message: "invalid request body",
			},
		})
		return
	}

	if err := req.validate(uh.validate); err != nil {
		writeValidationError(w, req, err)
		return
	}

	ctx := r.Context()

	userID, err := uh.uc.Login(ctx, &usecase.UserLoginInput{
		Email:    req.Email,
		Password: req.Password,
	})

	if err != nil {
		writeError(w, http.StatusInternalServerError, ErrorResponse{
			Error: APIError{
				Code:    "INTERNAL_SERVER_ERROR",
				Message: "Internal server error",
			},
		})
		return
	}

	uh.session.Put(ctx, "authenticatedUserID", userID)
	writeSuccess(w, http.StatusOK, SuccessResponse{
		Data: "Login successfully!",
	})
}
