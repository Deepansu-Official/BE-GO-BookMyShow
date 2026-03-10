package models

import "gorm.io/gorm"

// Language Model
// Contains ID, CreatedAt, UpdatedAt, DeletedAt through GORM Models
type Language struct {
	gorm.Model

	// Name of the language
	Name string `gorm:"uniqueIndex;type:varchar(100);not null" json:"name"`
}
