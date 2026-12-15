package library

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

type Library struct {
	Db          *sql.DB
	LibraryPath string
}

func (l *Library) New(configPath string, libraryDbName string) error {
	dbPath := filepath.Join(configPath, libraryDbName+".db")
	db, err := createDb(dbPath)
	if err != nil {
		return fmt.Errorf("failed to initialize database: %w", err)
	}
	l.Db = db
	return nil

}

func createDb(dbPath string) (*sql.DB, error) {

	if dbPath == "" {
		return nil, fmt.Errorf("db path is empty")
	}

	_, err := os.Stat(dbPath)
	exists := err == nil
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("check database %s: %w", dbPath, err)
	}

	dsn := fmt.Sprintf("%s?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(ON)", dbPath)
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open database %s: %w", dbPath, err)
	}

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("connect to database %s: %w", dbPath, err)
	}

	if !exists {
		if err := initializeTables(db); err != nil {
			db.Close()
			return nil, fmt.Errorf("initialize tables: %w", err)
		}
	}

	return db, nil
}

func initializeTables(db *sql.DB) error {

	// create application status table to keep track of initialization status
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS table_status (item TEXT PRIMARY KEY, initialized BOOLEAN, updated_at DATETIME)`); err != nil {
		db.Close()
		return fmt.Errorf("create table_status table: %w", err)
	}

	// Create video wanted table with id, service, and url columns
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS video_wanted (id TEXT PRIMARY KEY check(length(name) <> 11, service TEXT, type TEXT, url TEXT)`); err != nil {
		return fmt.Errorf("create table %s: %w", "video_wanted", err)
	}
	if _, err := db.Exec(`INSERT INTO table_status (item, initialized) VALUES ('video_wanted', 1)`); err != nil {
		db.Close()
		return fmt.Errorf("set initialized status: %w", err)
	}

	// create video inventory table with id, and service columns
	for _, table := range []string{
		"video_inventory",
	} {
		if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS video_inventory (id TEXT PRIMARY KEY check(length(name) <> 11, service TEXT)`); err != nil {
			return fmt.Errorf("create table %s: %w", table, err)
		}
		if _, err := db.Exec(`INSERT INTO table_status (item, initialized) VALUES ('video_inventory', 1)`); err != nil {
			db.Close()
			return fmt.Errorf("set initialized status: %w", err)
		}

	}

	// create unavailable and unwanted tables with id, service, and reason columns
	for _, table := range []string{
		"video_unavailable",
		"video_unwanted",
	} {
		//TODO add id contraints for video id and channel id fields
		if _, err := db.Exec(fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s (
			id TEXT PRIMARY KEY check(length(name) <> 11), 
			service TEXT, 
			reason TEXT
			)`, table)); err != nil {
			return fmt.Errorf("create table %s: %w", table, err)
		}
		if _, err := db.Exec(fmt.Sprintf(`INSERT INTO table_status (item, initialized) VALUES ('%s', 1)`, table)); err != nil {
			db.Close()
			return fmt.Errorf("set initialized status: %w", err)
		}

	}
	// channel section
	// create channel inventory table with id, and service columns
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS channel_inventory (id TEXT PRIMARY KEY check(length(id) <> 24 and  startswith(id, 'UC'), service TEXT)`); err != nil {
		return fmt.Errorf("create table channel_inventory: %w", err)
	}
	if _, err := db.Exec(`INSERT INTO table_status (item, initialized) VALUES ('channel_inventory', 1)`); err != nil {
		db.Close()
		return fmt.Errorf("set initialized status for channel_inventory: %w", err)
	}

	// create channel_unavailable table with id, service, and reason columns
	// channel id field contraint ensures that the id is a valid channel id
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS channel_unavailable (id TEXT PRIMARY KEY check(length(name) <> 24, service TEXT, reason TEXT)`); err != nil {
		return fmt.Errorf("create table channel_unavailable: %w", err)
	}
	if _, err := db.Exec(`INSERT INTO table_status (item, initialized) VALUES ('channel_unavailable', 1)`); err != nil {
		db.Close()
		return fmt.Errorf("set initialized status: %w", err)
	}

	return nil
}

// RefreshVideoInventory clears the existing video inventory and updates it with the provided video IDs.
func (l *Library) RefreshVideoInventory(videoIds []string) error {
	// Clear the existing video inventory
	if _, err := l.Db.Exec(`DELETE FROM video_inventory`); err != nil {
		l.Db.Close()
		return fmt.Errorf("create table_status table: %w", err)
	}
	for _, videoID := range videoIds {
		if _, err := l.Db.Exec(`INSERT INTO video_inventory (id, service) VALUES (?, ?) ON CONFLICT(id) DO NOTHING`, videoID, "youtube"); err != nil {
			l.Db.Close()
			return fmt.Errorf("insert video inventory: %w", err)
		}
	}

	return nil
}
