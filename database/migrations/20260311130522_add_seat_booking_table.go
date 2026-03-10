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
	goose.AddMigrationContext(upAddSeatAndBookingTable, downAddSeatAndBookingTable)
}

func upAddSeatAndBookingTable(ctx context.Context, tx *sql.Tx) error {
	db, err := gorm.Open(postgres.New(postgres.Config{
		Conn: tx,
	}), &gorm.Config{})

	if err != nil {
		return err
	}

	return db.AutoMigrate(&models.Seat{}, &models.Booking{})
}

func downAddSeatAndBookingTable(ctx context.Context, tx *sql.Tx) error {
	db, err := gorm.Open(postgres.New(postgres.Config{Conn: tx}))

	if err != nil {
		return err
	}

	db.Exec("DROP TABLE IF EXISTS booking_seats")

	return db.Migrator().DropTable(&models.Seat{}, &models.Booking{})
}
