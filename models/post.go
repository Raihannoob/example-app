package models

import (
	"time"

	"go.laravel.com/model"
)

type Post struct {
	model.Model

	ID        int64      `json:"id"`
	Title     string     `json:"title"`
	Body      string     `json:"body"`
	CreatedAt *time.Time `json:"created_at"`
	UpdatedAt *time.Time `json:"updated_at"`
}
