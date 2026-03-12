package models

import "gorm.io/gorm"

// City Model
// Contains ID, CreatedAt, UpdatedAt, DeletedAt through GORM Models
type City struct {
	gorm.Model

	// Name of the city
	Name string `gorm:"uniqueIndex;type:varchar(100);not null" json:"name"`
}
