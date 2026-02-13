package entities

import "time"

type Post struct {
	ID         string
	CreatedAt  time.Time
	UpdatedAt  time.Time
	DeletedAt  *time.Time
	Title      string
	CategoryID string
	Author     string
	Content    string
}
