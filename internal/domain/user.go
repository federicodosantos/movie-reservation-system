package domain

import "time"

type User struct {
	ID        int64
	Name      string
	Email     string
	Password  string
	RoleID    int
	CreatedAt time.Time
	UpdatedAt time.Time
}
