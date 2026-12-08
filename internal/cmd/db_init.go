package cmd

import (
	"database/sql"
	"fmt"
)

// initializeDb creates the database tables if they do not exist.
func initializeDb(db *sql.DB) error {
	// create application status table to keep track of initialization status
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS table_status (item TEXT PRIMARY KEY, initialized BOOLEAN, updated_at DATETIME)`); err != nil {
		db.Close()
		return fmt.Errorf("create table_status table: %w", err)
	}

	// Create video wanted table with id, service, and url columns
	for _, table := range []string{
		"video_wanted",
	} {
		if _, err := db.Exec(fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s (id TEXT PRIMARY KEY, service TEXT, type TEXT, url TEXT)`, table)); err != nil {
			return fmt.Errorf("create table %s: %w", table, err)
		}
		if _, err := db.Exec(fmt.Sprintf(`INSERT INTO application_status (item, initialized) VALUES (%s, 1)`, table)); err != nil {
			db.Close()
			return fmt.Errorf("set initialized status: %w", err)
		}

	}

	// create video inventory table with id, and service columns
	for _, table := range []string{
		"video_inventory",
		"channel_inventory",
	} {
		if _, err := db.Exec(fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s (id TEXT PRIMARY KEY, service TEXT)`, table)); err != nil {
			return fmt.Errorf("create table %s: %w", table, err)
		}
		if _, err := db.Exec(fmt.Sprintf(`INSERT INTO application_status (item, initialized) VALUES (%s, 1)`, table)); err != nil {
			db.Close()
			return fmt.Errorf("set initialized status: %w", err)
		}

	}
	// create unavailable and unwanted tables with id, service, and reason columns
	for _, table := range []string{
		"video_unavailable",
		"video_unwanted",
		"channel_unavailable",
	} {
		if _, err := db.Exec(fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s (id TEXT PRIMARY KEY, service TEXT, reason TEXT)`, table)); err != nil {
			return fmt.Errorf("create table %s: %w", table, err)
		}
		if _, err := db.Exec(fmt.Sprintf(`INSERT INTO application_status (item, initialized) VALUES (%s, 1)`, table)); err != nil {
			db.Close()
			return fmt.Errorf("set initialized status: %w", err)
		}

	}
	// mark the application as initialized
	if _, err := db.Exec(`INSERT INTO application_status (item, initialized) VALUES ('application', 1)`); err != nil {
		db.Close()
		return fmt.Errorf("set initialized status: %w", err)
	}

	return nil
}
