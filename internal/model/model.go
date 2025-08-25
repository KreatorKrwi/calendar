package model

import (
	"time"
)

type Event struct {
	ID        string    `json:"id" db:"id"`
	UserID    string    `json:"user_id" db:"user_id"`
	Date      time.Time `json:"date" db:"date"`
	EventText string    `json:"event_text" db:"event_text"`
}

type CreateEventRequest struct {
	UserID    string `json:"user_id" binding:"required"`
	Date      string `json:"date" binding:"required"`
	EventText string `json:"event" binding:"required"`
}

type UpdateEventRequest struct {
	ID        string `json:"id" binding:"required"`
	EventText string `json:"event" binding:"required"`
}

type DeleteEventRequest struct {
	EventID string `form:"event_id" binding:"required"`
}

type EventsRequest struct {
	UserID string `form:"user_id" binding:"required"`
	Date   string `form:"date" binding:"required"`
}

type Response struct {
	Result any    `json:"result,omitempty"`
	Error  string `json:"error,omitempty"`
}
