package library

import (
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/sourcecodemage/yt-dl-utils/internal/common"
	"github.com/sourcecodemage/yt-dl-utils/internal/errs"
	_ "modernc.org/sqlite"
)

type Library struct {
	Db          *sql.DB
	LibraryPath string
}

func (l *Library) New(appHomeDir string, libraryDir string) error {
	dbPath := filepath.Join(appHomeDir, "library.db")
	db, err := createDb(dbPath)
	if err != nil {
		return errs.Errorf("createDb: dbPath %s: %w", dbPath, err)
	}
	l.Db = db
	l.LibraryPath = libraryDir
	return nil
}

func createDb(dbPath string) (*sql.DB, error) {

	if dbPath == "" {
		return nil, errs.Errorf("db path is empty")
	}

	_, err := os.Stat(dbPath)
	// exists := err == nil
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("check database %s: %w", dbPath, errs.Wrap(err))
	}

	dsn := fmt.Sprintf("%s?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(ON)", dbPath)
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("createDb: open database %s: %w", dbPath, errs.Wrap(err))
	}

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("createDb: connect to database %s: %w", dbPath, errs.Wrap(err))
	}

	if err := initializeTables(db); err != nil {
		db.Close()
		return nil, fmt.Errorf("createDb: initialize tables: %w", errs.Wrap(err))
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
		return fmt.Errorf("create table_status table: %w", errs.Wrap(err))
	}

	// Create video wanted table with id, service, and url columns
	// containds links to videos, playlists, and channel video pages.
	if _, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS video_wanted (
			service TEXT NOT NULL DEFAULT 'youtube', 
			type TEXT NOT NULL, 
			url TEXT PRIMARY KEY, 
			description TEXT DEFAULT ''
			)`); err != nil {
		return fmt.Errorf("create table %s: %w", "video_wanted", errs.Wrap(err))
	}

	// create video inventory,unavailable, and unwanted tables with id, service, and reason columns
	for _, table := range []string{
		"video_inventory",
		"video_unavailable",
		"video_unwanted",
	} {
		if _, err := db.Exec(fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s (
			id TEXT PRIMARY KEY check(length(id) == 11), 
			service TEXT NOT NULL DEFAULT 'youtube', 
			reason TEXT NOT NULL DEFAULT ''
			)`, table)); err != nil {
			return fmt.Errorf("create table %s: %w", table, errs.Wrap(err))
		}
	}

	// channel section
	// create channel inventory and channel unavailable tables with id, service ,and reason columns
	for _, table := range []string{
		"channel_inventory",
		"channel_unavailable",
	} {
		if _, err := db.Exec(fmt.Sprintf(`
		CREATE TABLE IF NOT EXISTS %s (
			id TEXT PRIMARY KEY check(length(id) == 24 and id LIKE 'UC%%'), 
		service TEXT DEFAULT 'youtube', 
		reason TEXT DEFAULT ''
			)`, table)); err != nil {
			return fmt.Errorf("create table %s: %w", table, errs.Wrap(err))
		}
	}
	return nil
}

// RefreshChannelInventory clears the existing channel inventory and updates it with the provided channel IDs.
func (l *Library) RefreshChannelInventory(channelIds []string) error {
	// Clear the existing channel inventory
	if _, err := l.Db.Exec(`DELETE FROM channel_inventory`); err != nil {
		l.Db.Close()
		return fmt.Errorf("delete from channel_inventory table: %w", errs.Wrap(err))
	}
	for _, channelId := range channelIds {
		if _, err := l.Db.Exec(`INSERT INTO channel_inventory (id, service, reason) VALUES (?, ?, ?) ON CONFLICT(id) DO NOTHING`, channelId, "youtube", ""); err != nil {
			l.Db.Close()
			return fmt.Errorf("insert channel inventory: %w", errs.Wrap(err))
		}
	}

	return nil
}

// RefreshVideoInventory clears the existing video inventory and updates it with the provided video IDs.
func (l *Library) RefreshVideoInventory(videoIds []string) error {
	// Clear the existing video inventory
	if _, err := l.Db.Exec(`DELETE FROM video_inventory`); err != nil {
		l.Db.Close()
		return fmt.Errorf("delete from video_inventory table: %w", errs.Wrap(err))
	}
	for _, videoID := range videoIds {
		if _, err := l.Db.Exec(`INSERT INTO video_inventory (id, service) VALUES (?, ?) ON CONFLICT(id) DO NOTHING`, videoID, "youtube"); err != nil {
			l.Db.Close()
			return fmt.Errorf("insert video inventory: %w", errs.Wrap(err))
		}
	}

	return nil
}

func (l *Library) GetVideoRecords(tableName string, v *[]common.VideoRecord) error {

	rows, err := l.Db.Query(fmt.Sprintf("SELECT id, service FROM %s", tableName))
	if err != nil {

		return fmt.Errorf("Fetch from table %s: %w", tableName, errs.Wrap(err))
	}
	defer rows.Close()
	for rows.Next() {
		var videoID, service string
		if err := rows.Scan(&videoID, &service); err != nil {
			return fmt.Errorf("scan row from table %s: %w", tableName, errs.Wrap(err))
		}
		*v = append(*v, common.VideoRecord{
			Id:      videoID,
			Service: service,
			Reason:  "",
		})
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate rows from table %s: %w", tableName, errs.Wrap(err))
	}
	return nil
}

func (l *Library) GetVideoInventory(v *[]common.VideoRecord) error {
	return l.GetVideoRecords("video_inventory", v)
}

func (l *Library) GetVideoUnwanted(v *[]common.VideoRecord) error {
	return l.GetVideoRecords("video_unwanted", v)
}

func (l *Library) GetVideoUnavailable(v *[]common.VideoRecord) error {
	return l.GetVideoRecords("video_unavailable", v)
}

func (l *Library) GetVideoWanted(u *[]string) error {
	rows, err := l.Db.Query(fmt.Sprintf("SELECT url FROM %s", "video_wanted"))
	if err != nil {
		return fmt.Errorf("Fetch from table %s: %w", "video_wanted", errs.Wrap(err))
	}
	defer rows.Close()
	for rows.Next() {
		var url string
		if err := rows.Scan(&url); err != nil {
			return fmt.Errorf("scan row from table %s: %w", "video_wanted", errs.Wrap(err))
		}
		*u = append(*u, url)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate rows from table %s: %w", "video_wanted", errs.Wrap(err))
	}
	return nil

}

func (l *Library) GetChannelWanted(ids *[]string) error {
	rows, err := l.Db.Query(fmt.Sprintf("SELECT id FROM %s", "channel_inventory"))
	if err != nil {
		return fmt.Errorf("Fetch from table %s: %w", "channel_inventory", errs.Wrap(err))
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return fmt.Errorf("scan row from table %s: %w", "channel_inventory", errs.Wrap(err))
		}
		*ids = append(*ids, id)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate rows from table %s: %w", "channel_inventory", errs.Wrap(err))
	}
	return nil

}

func (l *Library) LoadSeedData(seedDir string) error {

	videoUnavailableFile := filepath.Join(seedDir, "video_unavailable.sql")
	if _, err := os.Stat(videoUnavailableFile); err == nil {
		data, err := os.ReadFile(videoUnavailableFile)
		if err != nil {
			return fmt.Errorf("read SQL file %s: %w", "video_unavailable.sql", errs.Wrap(err))
		} else {
			videoUnavailableSQL := string(data)
			if _, err := l.Db.Exec(videoUnavailableSQL); err != nil {
				return fmt.Errorf("execute SQL from file: %w", errs.Wrap(err, slog.String("SQLFile", videoUnavailableSQL)))
			}
		}
	}

	videoUnwantedFile := filepath.Join(seedDir, "video_unavailable.sql")
	if _, err := os.Stat(videoUnwantedFile); err == nil {
		data, err := os.ReadFile(videoUnwantedFile)
		if err != nil {
			return fmt.Errorf("read SQL file %s: %w", "video_unavailable.sql", errs.Wrap(err))
		} else {
			videoUnwantedSQL := string(data)
			if _, err := l.Db.Exec(videoUnwantedSQL); err != nil {
				return fmt.Errorf("execute SQL from file: %w", errs.Wrap(err, slog.String("SQLFile", videoUnwantedSQL)))
			}
		}
	}

	videoWantedFile := filepath.Join(seedDir, "video_wanted.sql")
	if _, err := os.Stat(videoWantedFile); err == nil {
		data, err := os.ReadFile(videoWantedFile)
		if err != nil {
			return fmt.Errorf("read SQL file %s: %w", "video_unavailable.sql", errs.Wrap(err))
		} else {
			videoWantedSQL := string(data)
			if _, err := l.Db.Exec(videoWantedSQL); err != nil {
				return fmt.Errorf("execute SQL from file: %w", errs.Wrap(err, slog.String("SQLFile", videoWantedSQL)))
			}
		}
	}

	channelUnavailableFile := filepath.Join(seedDir, "channel_unavailable.sql")
	if _, err := os.Stat(channelUnavailableFile); err == nil {
		data, err := os.ReadFile(channelUnavailableFile)
		if err != nil {
			return fmt.Errorf("read SQL file %s: %w", "video_unavailable.sql", errs.Wrap(err))
		} else {
			channelUnavailableSQL := string(data)
			if _, err := l.Db.Exec(channelUnavailableSQL); err != nil {
				return fmt.Errorf("execute SQL from file: %w", errs.Wrap(err, slog.String("SQLFile", channelUnavailableSQL)))
			}
		}
	}

	return nil
}
