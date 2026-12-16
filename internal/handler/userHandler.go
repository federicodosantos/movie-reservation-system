package handler

import (
	"context"
	"encoding/json/v2"
	"errors"
	"log"
	"net/http"

	"github.com/alexedwards/scs/v2"
	"github.com/federicodosantos/movieReservationSystem/internal/domain"
	"github.com/federicodosantos/movieReservationSystem/internal/usecase"
	"github.com/go-playground/validator/v10"
)

type IUserUsecase interface {
	Register(ctx context.Context, req *usecase.UserRegisterInput) (*domain.User, error)
	Login(ctx context.Context, req *usecase.UserLoginInput) (*usecase.UserLoginResponse, error)
	GetUserByID(ctx context.Context, userID int64) (*domain.User, error)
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
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Email     string `json:"email"`
	RoleID    int    `json:"role_id"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

func toUserResponse(mu *domain.User) *UserResponse {
	return &UserResponse{
		ID:        mu.ID,
		Name:      mu.Name,
		Email:     mu.Email,
		RoleID:    mu.RoleID,
		CreatedAt: timeConversion(mu.CreatedAt),
		UpdatedAt: timeConversion(mu.UpdatedAt),
	}
}

func (uh *UserHandler) UserRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /register", func(w http.ResponseWriter, r *http.Request) {
		uh.Register(w, r)
	})

	mux.HandleFunc("POST /login", func(w http.ResponseWriter, r *http.Request) {
		uh.Login(w, r)
	})

	mux.HandleFunc("GET /user", func(w http.ResponseWriter, r *http.Request) {
		uh.GetUserData(w, r)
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
		if errors.Is(err, domain.ErrEmailAlreadyExists) {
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

	resp := toUserResponse(user)

	writeSuccess(w, http.StatusCreated, SuccessResponse{
		Data: resp,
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

	resp, err := uh.uc.Login(ctx, &usecase.UserLoginInput{
		Email:    req.Email,
		Password: req.Password,
	})
	log.Print(err)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrNotFound):
			writeError(w, http.StatusNotFound, ErrorResponse{
				Error: APIError{
					Code:    "USER_NOT_FOUND",
					Message: "user not found",
				},
			})
			return
		default:
			writeError(w, http.StatusInternalServerError, ErrorResponse{
				Error: APIError{
					Code:    "INTERNAL_SERVER_ERROR",
					Message: "Internal server error",
				},
			})
			return
		}
	}

	uh.session.Put(ctx, authSessionKey, AuthSession{
		UserID: resp.UserID,
		RoleID: resp.RoleID,
	})
	writeSuccess(w, http.StatusOK, SuccessResponse{
		Data: "Login successfully!",
	})
}

func (uh *UserHandler) GetUserData(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	auth := uh.session.Get(r.Context(), authSessionKey).(AuthSession)
	user, err := uh.uc.GetUserByID(ctx, auth.UserID)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrNotFound):
			writeError(w, http.StatusUnauthorized, ErrorResponse{
				Error: APIError{
					Code:    "USER_NOT_FOUND",
					Message: "user data not found",
				},
			})
			return
		default:
			writeError(w, http.StatusInternalServerError, ErrorResponse{
				Error: APIError{
					Code:    "INTERNAL_SERVER_ERROR",
					Message: "internal server error",
				},
			})
			return
		}
	}

	resp := toUserResponse(user)

	writeSuccess(w, http.StatusOK, SuccessResponse{
		Data: resp,
	})
}
