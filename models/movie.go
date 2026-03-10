package models

import (
	"time"

	"gorm.io/gorm"
)

// Movie Model
// Contains ID, CreatedAt, UpdatedAt, DeletedAt through GORM Models
type Movie struct {
	gorm.Model
	// Name of the movie
	Name string `gorm:"type:varchar(100);not null" json:"name"`

	// Hosted poster image url for the movie
	PosterUrl string `gorm:"type:varchar(2000);not null" json:"poster_url"`

	// Hosted banner image url for the movie
	BannerUrl string `gorm:"type:varchar(2000);not null" json:"banner_url"`

	// Description of the movie
	Description string `gorm:"not null" json:"description"`

	// Duration of the movie
	Duration time.Duration `gorm:"not null;type:interval" json:"duration"`

	// Release date of the movie
	ReleaseDate time.Time `gorm:"not null;type:date" json:"release_date"`

	// Language Id for the movie (to be stored in database)
	LanguageID uint `gorm:"not null;index" json:"language_id"`

	// Language reference for gorm
	Language Language `gorm:"foreignKey:LanguageID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT" json:"language"`

	// Genre reference for gorm (many to many)
	Genres []Genre `gorm:"many2many:movie_genres;" json:"genres"`
}

// Genre Model
// Contains ID, CreatedAt, UpdatedAt, DeletedAt through GORM Models
type Genre struct {
	gorm.Model
	// Name of the genre
	Name string `gorm:"uniqueIndex;type:varchar(100);not null" json:"name"`

	// Movie reference for gorm (many to many)
	Movies []Movie `gorm:"many2many:movie_genres;" json:"movies"`
}
