package domain

import "time"

type Movie struct {
	ID        int64
	Name      string
	Slug      string
	GenreID   int
	GenreName string
	Price     int
	CreatedAt time.Time
	UpdatedAt time.Time
}
