package model

import "time"

type Todo struct {
	ID        int       `json:"id"`
	Text      string    `json:"text"`
	DueDate   time.Time `json:"due_date"`
	Completed bool      `json:"completed"`
}