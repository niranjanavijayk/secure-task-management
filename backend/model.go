package main

import "time"

type User struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Role  string `json:"role"`
}

type Task struct {
	ID          int64     `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	CreatedBy   int64     `json:"createdBy"`
	CreatedAt   time.Time `json:"createdAt"`
}

// Error is a business error; the handler layer maps Kind to an HTTP status.
type Error struct{ Kind, Msg string }

func (e Error) Error() string { return e.Msg }

var (
	ErrNotFound  = Error{"missing", "task not found"}
	ErrForbidden = Error{"forbidden", "you do not have access to this task"}
	ErrDuplicate = Error{"invalid", "email is already registered"}
)
