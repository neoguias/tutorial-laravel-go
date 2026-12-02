package models

import "time"

type ReadingStatus string

const (
	Pending ReadingStatus = "pending"
	Reading ReadingStatus = "reading"
	Read    ReadingStatus = "read"
)

type Book struct {
	ID        int64         `json:"id"`
	Title     string        `json:"title"`
	Author    string        `json:"author"`
	Status    ReadingStatus `json:"status" db:",default"`
	CreatedAt time.Time     `json:"created_at"`
	UpdatedAt time.Time     `json:"updated_at"`
}
