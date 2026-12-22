package models

import "time"

type Link struct {
	ID          int       `json:"id" example:"1"`
	UserID      int       `json:"user_id" example:"1"`
	OriginalURL string    `json:"original_url" example:"https://www.google.com"`
	ShortCode   string    `json:"short_code" example:"H65Gcu"`
	Clicks      int       `json:"clicks" example:"10"`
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
	ID           int       `json:"id" example:"1"`
	Email        string    `json:"email" example:"gg@gmail.com"`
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
