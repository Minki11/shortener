package models

import "time"

type Link struct {
	ID          int       `json:"id"`
	UserID      int       `json:"user_id"`
	OriginalURL string    `json:"original_url"`
	ShortCode   string    `json:"short_code"`
	Clicks      int       `json:"clicks"`
	Created_at  time.Time `json:"created_at"`
}

type CreateLinkRequest struct {
	URL string `json:"url"`
}

type LinkResponse struct {
	OriginalURL string `json:"original_url"`
	ShortCode   string `json:"short_code"`
}

type User struct {
	ID           int       `json:"id"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	CreatedAt    time.Time `json:"created_at"`
}

type RegisterRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type ClickEvent struct {
	LinkID int
	Code    string
	Source  string
	Date    time.Time
}
