package domain

import "time"

type Profile struct {
	UserID         int
	DisplayName    string
	AboutMe        *string
	ProfilePicture *string
	City           string

	Latitude  *float64
	Longitude *float64

	CreatedAt time.Time
	UpdatedAt time.Time
}
