package database

import (
	"database/sql"
	"embed"
)

//go:embed migrations.sql
var migrations embed.FS

func Migrate(db *sql.DB) error {
	b, err := migrations.ReadFile("migrations.sql")
	if err != nil {
		return err
	}
	_, err = db.Exec(string(b))
	return err
}
