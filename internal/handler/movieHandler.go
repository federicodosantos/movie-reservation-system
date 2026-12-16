package handler

import (
	"context"
	"encoding/json/v2"
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/federicodosantos/movieReservationSystem/internal/domain"
	"github.com/federicodosantos/movieReservationSystem/internal/usecase"
	"github.com/go-playground/validator/v10"
)

type IMovieUsecase interface {
	Create(ctx context.Context, req *domain.Movie) error
	Update(ctx context.Context, movieID int64, req usecase.UpdateMovieInput) error
	Delete(ctx context.Context, movieID int64) error
	GetByID(ctx context.Context, movieID int64) (*domain.Movie, error)
	GetAll(ctx context.Context, page int) ([]*domain.Movie, error)
}

type MovieHandler struct {
	mu IMovieUsecase
	v  *validator.Validate
}

func NewMovieHandler(mu IMovieUsecase, v *validator.Validate) *MovieHandler {
	return &MovieHandler{
		mu: mu,
		v:  v,
	}
}

type CreateMovieRequest struct {
	Name    string `json:"name" validate:"required,max=100"`
	GenreID int    `json:"genre_id" validate:"required,gt=0"`
	Price   int    `json:"price" validate:"required,gt=0"`
}

func (cr CreateMovieRequest) validate(v *validator.Validate) error {
	return v.Struct(cr)
}

type UpdateMovieRequest struct {
	Name    *string `json:"name,omitempty" validate:"omitempty,max=100"`
	GenreID *int    `json:"genre_id,omitempty" validate:"omitempty,gt=0"`
	Price   *int    `json:"price,omitempty" validate:"omitempty,gt=0"`
}

func (ur UpdateMovieRequest) validate(v *validator.Validate) error {
	return v.Struct(ur)
}

type MovieResponse struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Slug      string `json:"slug"`
	GenreID   int    `json:"genre_id"`
	GenreName string `json:"genre_name"`
	Price     int    `json:"price"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

func ToMovieResponse(movie *domain.Movie) *MovieResponse {
	if movie == nil {
		return nil
	}

	return &MovieResponse{
		ID:        movie.ID,
		Name:      movie.Name,
		Slug:      movie.Slug,
		GenreID:   movie.GenreID,
		GenreName: movie.GenreName,
		Price:     movie.Price,
		CreatedAt: timeConversion(movie.CreatedAt),
		UpdatedAt: timeConversion(movie.UpdatedAt),
	}
}
func (mh *MovieHandler) Create(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	var req CreateMovieRequest
	if err := json.UnmarshalRead(
		r.Body,
		&req,
		json.RejectUnknownMembers(true)); err != nil {
		writeError(w, http.StatusBadRequest, ErrorResponse{
			Error: APIError{
				Code:    "INVALID_REQUEST_BODY",
				Message: "invalid request body",
			},
		})
		return
	}

	if err := req.validate(mh.v); err != nil {
		writeValidationError(w, req, err)
		return
	}

	ctx := r.Context()

	if err := mh.mu.Create(ctx, &domain.Movie{
		Name:    req.Name,
		GenreID: req.GenreID,
		Price:   req.Price,
	}); err != nil {
		switch {
		case errors.Is(err, domain.ErrSlugTaken):
			writeError(w, http.StatusConflict, ErrorResponse{
				Error: APIError{
					Code:    "SLUG_ALREADY_EXISTS",
					Message: "slug already exists",
				},
			})
		default:
			writeError(w, http.StatusInternalServerError, ErrorResponse{
				Error: APIError{
					Code:    "INTERNAL_SERVER_ERROR",
					Message: "internal server error",
				},
			})
		}
	}

	writeSuccess(w, http.StatusCreated, SuccessResponse{
		Data: "Successfully create movie",
	})
}

func (mh *MovieHandler) Update(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	var req UpdateMovieRequest
	if err := json.UnmarshalRead(
		r.Body,
		&req,
		json.RejectUnknownMembers(true)); err != nil {
		writeError(w, http.StatusBadRequest, ErrorResponse{
			Error: APIError{
				Code:    "INVALID_REQUEST_BODY",
				Message: "invalid request body",
			},
		})
		return
	}

	if err := req.validate(mh.v); err != nil {
		writeValidationError(w, req, err)
		return
	}

	ctx := r.Context()

	strMovieID := r.PathValue("id")
	movieID, err := strconv.Atoi(strMovieID)
	if err != nil || movieID < 1 {
		writeError(w, http.StatusBadRequest, ErrorResponse{
			Error: APIError{
				Code:    "INVALID_FORMAT",
				Message: "invalid movie id",
			},
		})
		return
	}

	if err := mh.mu.Update(ctx, int64(movieID), usecase.UpdateMovieInput{
		Name:    req.Name,
		GenreID: req.GenreID,
		Price:   req.Price,
	}); err != nil {
		switch {
		case errors.Is(err, domain.ErrNotFound):
			writeError(w, http.StatusNotFound, ErrorResponse{
				Error: APIError{
					Code:    "DATA_NOT_FOUND",
					Message: "Movie not found",
				},
			})
			return
		case errors.Is(err, domain.ErrSlugTaken):
			writeError(w, http.StatusConflict, ErrorResponse{
				Error: APIError{
					Code:    "SLUG_CONFLICT",
					Message: "slug already taken",
				},
			})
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

	writeSuccess(w, http.StatusOK, SuccessResponse{
		Data: "Successfully update movie",
	})
}

func (mh *MovieHandler) Delete(w http.ResponseWriter, r *http.Request) {
	strMovieID := r.PathValue("id")
	movieID, err := strconv.Atoi(strMovieID)
	if err != nil || movieID < 1 {
		writeError(w, http.StatusBadRequest, ErrorResponse{
			Error: APIError{
				Code:    "INVALID_FORMAT",
				Message: "invalid movie id",
			},
		})
		return
	}

	ctx := r.Context()

	if err := mh.mu.Delete(ctx, int64(movieID)); err != nil {
		switch {
		case errors.Is(err, domain.ErrNotFound):
			writeError(w, http.StatusNotFound, ErrorResponse{
				Error: APIError{
					Code:    "DATA_NOT_FOUND",
					Message: "Movie not found",
				},
			})
			return
		case errors.Is(err, domain.ErrUnexpectedRows):
			writeError(w, http.StatusInternalServerError, ErrorResponse{
				Error: APIError{
					Code:    "INTERNAL SERVER ERROR",
					Message: "internal server error",
				},
			})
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

	writeSuccess(w, http.StatusOK, SuccessResponse{
		Data: "Movie has successfully deleted!",
	})
}

func (mh *MovieHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	strPage := r.URL.Query().Get("page")
	page := 1

	if strPage != "" {
		parsedPage, err := strconv.Atoi(strPage)
		if err != nil || parsedPage < 1 {
			writeError(w, http.StatusBadRequest, ErrorResponse{
				Error: APIError{
					Code:    "INVALID_FORMAT",
					Message: "invalid page format",
				},
			})
			return
		}
		page = parsedPage
	}

	movies, err := mh.mu.GetAll(r.Context(), page)
	if err != nil {
		writeError(w, http.StatusInternalServerError, ErrorResponse{
			Error: APIError{
				Code:    "INTERNAL_SERVER_ERROR",
				Message: "internal server error",
			},
		})
		return
	}

	responses := make([]*MovieResponse, 0, len(movies))

	for _, movie := range movies {
		responses = append(responses, ToMovieResponse(movie))
	}

	writeSuccess(w, http.StatusOK, SuccessResponse{
		Data: responses,
	})
}

func (mh *MovieHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	strMovieID := r.PathValue("id")

	movieID, err := strconv.ParseInt(strMovieID, 10, 64)
	if err != nil || movieID < 1 {
		writeError(w, http.StatusBadRequest, ErrorResponse{
			Error: APIError{
				Code:    "INVALID_FORMAT",
				Message: "invalid movie id",
			},
		})
		return
	}
	movie, err := mh.mu.GetByID(r.Context(), movieID)
	if err != nil {
		log.Print(err)
		switch {
		case errors.Is(err, domain.ErrNotFound):
			writeError(w, http.StatusNotFound, ErrorResponse{
				Error: APIError{
					Code:    "DATA_NOT_FOUND",
					Message: "movie not found",
				},
			})
		default:
			writeError(w, http.StatusInternalServerError, ErrorResponse{
				Error: APIError{
					Code:    "INTERNAL_SERVER_ERROR",
					Message: "internal server error",
				},
			})
		}
		return
	}

	writeSuccess(w, http.StatusOK, SuccessResponse{
		Data: ToMovieResponse(movie),
	})
}

func (mh *MovieHandler) MovieRoutes(mux *http.ServeMux, middleware *Middleware) {
	mux.Handle("POST /movies", middleware.RequireAuthentication(
		middleware.RequireAdmin(http.HandlerFunc(mh.Create))))

	mux.Handle("PATCH /movies/{id}", middleware.RequireAuthentication(
		middleware.RequireAdmin(http.HandlerFunc(mh.Update))))

	mux.Handle("DELETE /movies/{id}", middleware.RequireAuthentication(
		middleware.RequireAdmin(http.HandlerFunc(mh.Delete))))

	mux.Handle("GET /movies/{id}", middleware.RequireAuthentication(
		http.HandlerFunc(mh.GetByID)))

	mux.Handle("GET /movies", middleware.RequireAuthentication(
		http.HandlerFunc(mh.GetAll)))
}
