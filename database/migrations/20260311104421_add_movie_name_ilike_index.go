package migrations

import (
	"context"
	"database/sql"

	"github.com/pressly/goose/v3"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func init() {
	goose.AddMigrationContext(upAddMovieNameIlikeIndex, downAddMovieNameIlikeIndex)
}

func upAddMovieNameIlikeIndex(ctx context.Context, tx *sql.Tx) error {
	db, err := gorm.Open(postgres.New(postgres.Config{
		Conn: tx,
	}), &gorm.Config{})
	if err != nil {
		return err
	}

	return db.Exec("CREATE INDEX IF NOT EXISTS idx_movie_name_btree ON movies USING btree (name);").Error
}

func downAddMovieNameIlikeIndex(ctx context.Context, tx *sql.Tx) error {
	db, err := gorm.Open(postgres.New(postgres.Config{
		Conn: tx,
	}), &gorm.Config{})
	if err != nil {
		return err
	}

	return db.Exec("DROP INDEX IF EXISTS idx_movie_name_btree").Error
}
