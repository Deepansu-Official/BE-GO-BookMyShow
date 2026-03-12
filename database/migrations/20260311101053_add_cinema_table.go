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
	goose.AddMigrationContext(upAddCinemaTable, downAddCinemaTable)
}

func upAddCinemaTable(ctx context.Context, tx *sql.Tx) error {
	db, err := gorm.Open(postgres.New(postgres.Config{
		Conn: tx,
	}), &gorm.Config{})

	if err != nil {
		return err
	}

	return db.AutoMigrate(&models.Cinema{})
}

func downAddCinemaTable(ctx context.Context, tx *sql.Tx) error {
	db, err := gorm.Open(postgres.New(postgres.Config{
		Conn: tx,
	}), &gorm.Config{})

	if err != nil {
		return err
	}

	return db.Migrator().DropTable(&models.Cinema{})
}
