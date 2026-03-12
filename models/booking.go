package models

import (
	"gorm.io/gorm"
)

// BookingStatus - holds possible booking statuses
type BookingStatus uint8

const (
	// Defines that the booking is cancelled
	Cancelled BookingStatus = 0

	// Defines that the booking is active/booked
	Booked BookingStatus = 1
)

// Booking Model
// Contains ID, CreatedAt, UpdatedAt, DeletedAt through GORM Models
type Booking struct {
	gorm.Model

	// Slot Id for the booking
	SlotID uint `gorm:"not null;index" json:"slot_id"`

	// Slot reference for the GORM
	Slot Slot `gorm:"foreignKey:SlotID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT" json:"slot"`

	// User Id for the booking
	UserID uint `gorm:"not null;index" json:"user_id"`

	// User reference for the GORM
	User User `gorm:"foreignKey:UserID;constraint:OnDelete:RESTRICT" json:"user"`

	// Status of the booking
	Status BookingStatus `gorm:"type:smallint;default:0;check:status IN (0,1)" json:"status"`

	// Seats reference for gorm (many to many)
	Seats []Seat `gorm:"many2many:booking_seats;" json:"seats"`
}
