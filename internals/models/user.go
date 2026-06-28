package models

import "time"

type User struct {
	ID        int64
	Email     string
	PasswordHash  string
	EmailVerified bool
	CreatedAt time.Time
	UpdatedAt time.Time
}