package models

import "gorm.io/gorm"

// User Model
// Contains ID, CreatedAt, UpdatedAt, DeletedAt through GORM Models
type User struct {
	gorm.Model
	// Name of the user
	Name string `gorm:"type:varchar(100);not null" json:"name"`

	// Email of the user
	Email string `gorm:"uniqueIndex;type:varchar(255);not null" json:"email"`

	// Phone number of the user
	Phone string `gorm:"type:varchar(15);not null" json:"phone"`

	// Password of the user
	Password string `gorm:"type:varchar(255);not null"`
}
