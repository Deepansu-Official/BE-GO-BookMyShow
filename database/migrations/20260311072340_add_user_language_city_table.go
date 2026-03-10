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
	// AddMigrationContext expects func(context.Context, *sql.Tx) error
	goose.AddMigrationContext(upAddUserLanguageCityTable, downAddUserLanguageCityTable)
}

func upAddUserLanguageCityTable(ctx context.Context, tx *sql.Tx) error {
	db, err := gorm.Open(postgres.New(postgres.Config{
		Conn: tx,
	}), &gorm.Config{})

	if err != nil {
		return err
	}

	return db.AutoMigrate(&models.User{}, &models.City{}, &models.Language{})
}

func downAddUserLanguageCityTable(ctx context.Context, tx *sql.Tx) error {
	db, err := gorm.Open(postgres.New(postgres.Config{
		Conn: tx,
	}), &gorm.Config{})
	
	if err != nil {
		return err
	}

	return db.Migrator().DropTable(&models.User{}, &models.City{}, &models.Language{})
}
