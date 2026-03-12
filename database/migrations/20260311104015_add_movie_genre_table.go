package migrations

import (
	"context"
	"database/sql"

	"github.com/Deepansu-Official/BE-BOOKMYSHOW-GO/models"
	"github.com/pressly/goose/v3"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func init() {
	goose.AddMigrationContext(upAddMovieGenreTable, downAddMovieGenreTable)
}

func upAddMovieGenreTable(ctx context.Context, tx *sql.Tx) error {
	db, err := gorm.Open(postgres.New(postgres.Config{
		Conn: tx,
	}), &gorm.Config{})

	if err != nil {
		return err
	}

	return db.AutoMigrate(&models.Movie{}, &models.Genre{})
}

func downAddMovieGenreTable(ctx context.Context, tx *sql.Tx) error {
	db, _ := gorm.Open(postgres.New(postgres.Config{Conn: tx}))

	db.Exec("DROP TABLE IF EXISTS movie_genres")

	return db.Migrator().DropTable(&models.Movie{}, &models.Genre{})
}
