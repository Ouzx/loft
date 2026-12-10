// Package db holds the loft's SQLite file: its migrations, and its queries as sqlc writes them.
package db

import (
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"io/fs"

	_ "modernc.org/sqlite"
)

//go:embed migrations/*.sql
var migrations embed.FS

// Open opens the file, and brings its tables up to date before anyone reads them.
func Open(path string) (*sql.DB, error) {
	store, err := sql.Open("sqlite", path+"?_foreign_keys=on&_time_format=sqlite&_timezone=UTC")
	if err != nil {
		return nil, err
	}
	// One connection: two letters can't pick the same pigeon at once, and ":memory:" stays one database.
	store.SetMaxOpenConns(1)
	if err := migrate(store); err != nil {
		return nil, errors.Join(err, store.Close())
	}
	return store, nil
}

// migrate runs the files the database hasn't seen, in order. SQLite's user_version counts the ones it has.
func migrate(store *sql.DB) error {
	files, err := fs.Glob(migrations, "migrations/*.sql")
	if err != nil {
		return err
	}
	var done int
	if err := store.QueryRow("PRAGMA user_version").Scan(&done); err != nil {
		return err
	}
	if done > len(files) {
		return fmt.Errorf("this database is newer than this loft: it has run %d migrations, and there are %d here", done, len(files))
	}
	for i, file := range files[done:] {
		if err := runOne(store, file, done+i+1); err != nil {
			return fmt.Errorf("%s: %w", file, err)
		}
	}
	return nil
}

// runOne runs a file and counts it in one transaction, so a file that fails halfway leaves nothing behind.
func runOne(store *sql.DB, file string, version int) error {
	script, err := migrations.ReadFile(file)
	if err != nil {
		return err
	}
	tx, err := store.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(string(script)); err != nil {
		return err
	}
	if _, err := tx.Exec(fmt.Sprintf("PRAGMA user_version = %d", version)); err != nil {
		return err
	}
	return tx.Commit()
}
