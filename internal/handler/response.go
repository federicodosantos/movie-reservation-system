package handler

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"time"

	"github.com/go-playground/validator/v10"
)

type SuccessResponse struct {
	Data any `json:"data"`
}

type ErrorResponse struct {
	Error APIError `json:"error"`
}

type APIError struct {
	Code    string             `json:"code"`
	Message string             `json:"message"`
	Fields  []FieldErrorDetail `json:"fields,omitempty"`
}

type FieldErrorDetail struct {
	Field   string `json:"field"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

func writeJSON(w http.ResponseWriter, statusCode int, payload any) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	_, err = w.Write(data)
	if err != nil {
		return fmt.Errorf("failed to write by into response body: %w", err)
	}

	return nil
}

func writeError(w http.ResponseWriter, status int, resp ErrorResponse) error {
	return writeJSON(w, status, resp)
}

func writeSuccess(w http.ResponseWriter, status int, resp SuccessResponse) error {
	return writeJSON(w, status, resp)
}

func writeValidationError(w http.ResponseWriter, req any, err error) {
	var validationErrors validator.ValidationErrors
	if !errors.As(err, &validationErrors) {
		writeError(w, http.StatusBadRequest, ErrorResponse{
			APIError{
				Code:    "VALIDATION_ERROR",
				Message: "request validation failed",
			},
		})
		return
	}

	fields := make([]FieldErrorDetail, 0, len(validationErrors))

	for _, fieldErr := range validationErrors {
		fields = append(fields, FieldErrorDetail{
			Field:   jsonFieldName(req, fieldErr.StructField()),
			Code:    fieldErr.Tag(),
			Message: validationMessage(fieldErr),
		})
	}

	writeError(w, http.StatusBadRequest, ErrorResponse{
		APIError{
			Code:    "VALIDATION_ERROR",
			Message: "request validation failed",
			Fields:  fields,
		},
	})
}

func validationMessage(err validator.FieldError) string {
	switch err.Tag() {
	case "required":
		return "is required"
	case "email":
		return "must be a valid email address"
	case "min":
		return fmt.Sprintf("must be at least %s characters", err.Param())
	case "max":
		return fmt.Sprintf("must be at most %s characters", err.Param())
	case "gt":
		return fmt.Sprintf("must be greater than %s", err.Param())
	default:
		return "has an invalid value"
	}

}

func jsonFieldName(v any, structField string) string {
	t := reflect.TypeOf(v)

	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}

	if t.Kind() != reflect.Struct {
		return structField
	}

	field, ok := t.FieldByName(structField)
	if !ok {
		return structField
	}

	tag := field.Tag.Get("json")
	if tag == "" {
		return structField
	}

	name := strings.Split(tag, ",")[0]

	if name == "" || name == "-" {
		return structField
	}

	return name
}

func timeConversion(rawTime time.Time) string {
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		return ""
	}

	return rawTime.In(loc).Format("2006-01-02 15:04:05")
}
