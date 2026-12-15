package entity

import "time"

type User struct {
	ID           string    `json:"id" example:"b057e4f9-591e-464b-902e-5d89f7093696"`
	Username     string    `json:"username" example:"John Doe"`
	Email        string    `json:"email" example:"johndoe@gmail.com"`
	PasswordHash string    `json:"-"`
	CreatedAt    time.Time `json:"created_at" example:"2026-12-14T00:00:00Z"`
	UpdatedAt    time.Time `json:"updated_at" example:"2026-12-14T00:00:00Z"`
}
