package library

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/sourcecodemage/yt-dl-utils/internal/common"
	_ "modernc.org/sqlite"
)

type Library struct {
	Db          *sql.DB
	LibraryPath string
	LibraryName string
}

func (l *Library) New(configPath string, libraryDir string, libraryName string) error {
	dbPath := filepath.Join(configPath, libraryName+".db")
	db, err := createDb(dbPath)
	if err != nil {
		return fmt.Errorf("failed to initialize database: %w", err)
	}
	l.Db = db
	l.LibraryPath = libraryDir
	l.LibraryName = libraryName

	return nil

}

func createDb(dbPath string) (*sql.DB, error) {

	if dbPath == "" {
		return nil, fmt.Errorf("db path is empty")
	}

	_, err := os.Stat(dbPath)
	// exists := err == nil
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

	if err := initializeTables(db); err != nil {
		db.Close()
		return nil, fmt.Errorf("initialize tables: %w", err)
	}

	return db, nil
}

func initializeTables(db *sql.DB) error {

	// create application status table to keep track of initialization status
	if _, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS table_status (
			name TEXT PRIMARY KEY,
			updated_at DATETIME
			)`); err != nil {
		db.Close()
		return fmt.Errorf("create table_status table: %w", err)
	}

	// Create video wanted table with id, service, and url columns
	// containds links to videos, playlists, and channel video pages.
	if _, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS video_wanted (
			service TEXT, 
			type TEXT, 
			url TEXT PRIMARY KEY 
			)`); err != nil {
		return fmt.Errorf("create table %s: %w", "video_wanted", err)
	}

	// create unavailable and unwanted tables with id, service, and reason columns
	for _, table := range []string{
		"video_inventory",
		"video_unavailable",
		"video_unwanted",
	} {
		if _, err := db.Exec(fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s (
			id TEXT PRIMARY KEY check(length(id) == 11), 
			service TEXT, 
			reason TEXT
			)`, table)); err != nil {
			return fmt.Errorf("create table %s: %w", table, err)
		}
	}

	// channel section
	// create channel inventory table with id, and service columns
	if _, err := db.Exec(`
	CREATE TABLE IF NOT EXISTS channel_inventory (
		id TEXT PRIMARY KEY check(length(id) <> 24 and id LIKE 'UC%'), 
		service TEXT
		)`); err != nil {
		return fmt.Errorf("create table channel_inventory: %w", err)
	}

	// create channel_unavailable table with id, service, and reason columns
	// channel id field contraint ensures that the id is a valid channel id
	if _, err := db.Exec(`
	CREATE TABLE IF NOT EXISTS channel_unavailable (
		id TEXT PRIMARY KEY check(length(id) <> 24), 
		service TEXT, 
		reason TEXT
		)`); err != nil {
		return fmt.Errorf("create table channel_unavailable: %w", err)
	}
	return nil
}

// RefreshVideoInventory clears the existing video inventory and updates it with the provided video IDs.
func (l *Library) RefreshVideoInventory(videoIds []string) error {
	// Clear the existing video inventory
	if _, err := l.Db.Exec(`DELETE FROM video_inventory`); err != nil {
		l.Db.Close()
		return fmt.Errorf("delete from video_inventory table: %w", err)
	}
	for _, videoID := range videoIds {
		if _, err := l.Db.Exec(`INSERT INTO video_inventory (id, service) VALUES (?, ?) ON CONFLICT(id) DO NOTHING`, videoID, "youtube"); err != nil {
			l.Db.Close()
			return fmt.Errorf("insert video inventory: %w", err)
		}
	}

	return nil
}

func (l *Library) GetVideoInventory(v *[]common.VideoRecord) error {
	var tables = []string{"video_inventory", "video_unwanted", "video_unavailable"}
	for _, table := range tables {
		rows, err := l.Db.Query(fmt.Sprintf("SELECT id, service, reason FROM %s", table))
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var videoID, service, reason string
			if err := rows.Scan(&videoID, &service, &reason); err != nil {
				return err
			}
			*v = append(*v, common.VideoRecord{
				Id:      videoID,
				Service: service,
				Reason:  reason,
			})
		}
		if err := rows.Err(); err != nil {
			return err
		}
	}
	return nil

}
