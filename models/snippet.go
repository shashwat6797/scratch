package models

import "time"

type Snippet struct {
	ID          int64     `json:"-"`
	UUID        string    `json:"id"`
	UserID      int64     `json:"-"`
	Title       string    `json:"title"`
	Content     string    `json:"content"`
	Tags        string    `json:"tags"`
	Encrypted   bool      `json:"encrypted"`
	SearchIndex *string   `json:"-"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
