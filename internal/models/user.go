package models

type User struct {
	UserID       int    `json:"user_id" db:"user_id"`
	UserEmail    string `json:"user_email" db:"user_email"`
	UserPassword string `json:"user_password" db:"user_password"`
}
