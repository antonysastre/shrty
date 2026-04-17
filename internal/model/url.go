package model

import "time"

type URL struct {
	ID         int64      `json:"id"`
	ShortCode  string     `json:"short_code"`
	LongURL    string     `json:"long_url"`
	CreatedAt  time.Time  `json:"created_at"`
	ExpiresAt  *time.Time `json:"expires_at,omitempty"`
	ClickCount int64      `json:"click_count"`
}

type CreateURLRequest struct {
	LongURL   string     `json:"long_url" binding:"required"`
	ShortCode *string    `json:"short_code,omitempty"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
}

type UpdateURLRequest struct {
	LongURL   string     `json:"long_url,omitempty"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
}

type URLStats struct {
	ShortCode  string    `json:"short_code"`
	LongURL    string    `json:"long_url"`
	ClickCount int64     `json:"click_count"`
	CreatedAt  time.Time `json:"created_at"`
	ExpiresAt  *time.Time `json:"expires_at,omitempty"`
}

type URLListResponse struct {
	URLs      []URL `json:"urls"`
	Total     int64 `json:"total"`
	Page      int   `json:"page"`
	PageSize  int   `json:"page_size"`
}

type ErrorResponse struct {
	Error   string `json:"error"`
	Code    string `json:"code,omitempty"`
	Details string `json:"details,omitempty"`
}

type SuccessResponse struct {
	Message string `json:"message"`
}
