package migrations

import (
	"context"
	"database/sql"

	"github.com/pressly/goose/v3"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func init() {
	goose.AddMigrationContext(upAddLikeIndexToUsers, downRemoveLikeIndexToUsers)
}

func upAddLikeIndexToUsers(ctx context.Context, tx *sql.Tx) error {
	db, err := gorm.Open(postgres.New(postgres.Config{
		Conn: tx,
	}), &gorm.Config{})
	if err != nil {
		return err
	}

	return db.Exec("CREATE INDEX IF NOT EXISTS idx_user_email_btree ON users USING btree (email);").Error
}

func downRemoveLikeIndexToUsers(ctx context.Context, tx *sql.Tx) error {
	db, err := gorm.Open(postgres.New(postgres.Config{
		Conn: tx,
	}), &gorm.Config{})
	if err != nil {
		return err
	}

	return db.Exec("DROP INDEX IF EXISTS idx_user_email_btree").Error
}
