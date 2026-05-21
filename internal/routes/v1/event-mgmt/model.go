package eventmgmt

import (
	"github.com/jackc/pgx/v5/pgtype"
)

type CreateEventRequest struct {
	EventName   string      `json:"event_name"   validate:"required"`
	Description string      `json:"description"`
	EventDate   string      `json:"event_date"   validate:"required"` // YYYY-MM-DD
	StartTime   string      `json:"start_time"`                       // HH:MM
	EndTime     string      `json:"end_time"`
	Venue       string      `json:"venue"`
	City        string      `json:"city"`
	State       string      `json:"state"`
	Country     string      `json:"country"`
	Latitude    float64     `json:"latitude"`
	Longitude   float64     `json:"longitude"`
	LocationID  pgtype.UUID `json:"location_id"`
	BannerImage string      `json:"banner_image"`
}

type UpdateEventRequest struct {
	EventName   string      `json:"event_name"   validate:"required"`
	Description string      `json:"description"`
	EventDate   string      `json:"event_date"   validate:"required"`
	StartTime   string      `json:"start_time"`
	EndTime     string      `json:"end_time"`
	Venue       string      `json:"venue"`
	City        string      `json:"city"`
	State       string      `json:"state"`
	Country     string      `json:"country"`
	Latitude    float64     `json:"latitude"`
	Longitude   float64     `json:"longitude"`
	LocationID  pgtype.UUID `json:"location_id"`
	BannerImage string      `json:"banner_image"`
	Status      string      `json:"status"`
}

type UpdateEventStatusRequest struct {
	Status string `json:"status" validate:"required,oneof=UPCOMING ONGOING COMPLETED CANCELLED"`
}

type AssignUserRequest struct {
	UserID pgtype.UUID `json:"user_id" validate:"required"`
}
