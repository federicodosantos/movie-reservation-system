package domain

import "errors"

var (
	ErrEmailAlreadyExists = errors.New("email already exists")
	ErrUnexpectedRows     = errors.New("unexpected rows affected")
	ErrNotFound           = errors.New("data not found")
	ErrSlugTaken          = errors.New("slug already taken")
)
