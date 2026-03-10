package models

import "gorm.io/gorm"

// Cinema Model
// Contains ID, CreatedAt, UpdatedAt, DeletedAt through GORM Models
type Cinema struct {
	gorm.Model

	// Name of the Cinema
	Name string `gorm:"type:varchar(100);not null" json:"name"`

	// Hosted poster image url for the movie
	PosterUrl string `gorm:"type:varchar(2000);not null" json:"poster_url"`

	// Hosted banner image url for the movie
	BannerUrl string `gorm:"type:varchar(2000);not null" json:"banner_url"`

	// Address of the cinema
	Address string `gorm:"type:varchar(255);not null" json:"address"`

	// Number of rows in the cinema
	Rows uint8 `gorm:"not null" json:"rows"`

	// Number of seats in a row in the cinema
	SeatsPerRow uint8 `gorm:"not null" json:"seats_per_row"`

	// City Id for the cinema (to be stored in database)
	CityID uint `gorm:"not null;index" json:"city_id"`

	// City reference for gorm
	City City `gorm:"foreignKey:CityID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT" json:"city"`
}

// SeatStatus - holds possible seat statuses
type SeatStatus uint8

const (
	// Defines that the seat is active
	SeatActive SeatStatus = 0

	// Defines that the seat is inactive
	SeatInactive SeatStatus = 1
)

// Seat Model
// Contains ID, CreatedAt, UpdatedAt, DeletedAt through GORM Models
type Seat struct {
	gorm.Model

	// Cinema Id for the seat (to be stored in database)
	CinemaID uint `gorm:"not null;uniqueIndex:idx_cinema_seat" json:"cinema_id"`

	// City reference for gorm
	Cinema Cinema `gorm:"foreignKey:CinemaID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT" json:"cinema"`

	// Row number of the seat
	RowNumber uint8 `gorm:"not null;uniqueIndex:idx_cinema_seat" json:"row_number"`

	// Seat number of the seat
	SeatNumber uint `gorm:"not null;uniqueIndex:idx_cinema_seat" json:"seat_number"`

	// Status of the seat
	Status SeatStatus `gorm:"type:smallint;default:0;check:status IN (0,1)" json:"status"`

	// Bookings reference for gorm (many to many)
	Bookings []Booking `gorm:"many2many:booking_seats;" json:"bookings"`
}
