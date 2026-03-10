package models

import (
	"time"

	"gorm.io/gorm"
)

// Slot Model
// Contains ID, CreatedAt, UpdatedAt, DeletedAt through GORM Models
type Slot struct {
	gorm.Model

	// Price of the slot
	Price uint8 `gorm:"not null" json:"price"`

	// Starting time of the movie
	MovieStartsAt time.Time `gorm:"not null" json:"movie_starts_at"`

	// Ending time of the movie
	MovieEndsAt time.Time `gorm:"not null" json:"movie_ends_at"`

	// Cinema Id for the slot (to be stored in database)
	CinemaID uint `gorm:"not null;index" json:"cinema_id"`

	// Cinema reference for gorm
	Cinema Cinema `gorm:"foreignKey:CinemaID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT" json:"cinema"`

	// Movie Id for the slot (to be stored in database)
	MovieID uint `gorm:"not null;index" json:"movie_id"`

	// Movie reference for gorm
	Movie Movie `gorm:"foreignKey:MovieID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT" json:"movie"`
}
