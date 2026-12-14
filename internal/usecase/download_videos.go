package usecase

import (
	"database/sql"
	"fmt"
	"github.com/sourcecodemage/yt-dl-utils/internal/library"
)

// updateVideoInventory scans the given library directory for video files and updates the video inventory table
func updateVideoInventory(library *library.Library, libraryDir string) error {
	// find video files
	videoFiles, err := findFiles(libraryDir, videoFileRegex)
	if err != nil {
		return err
	}
	videoIds := make([]string, len(videoFiles))
	for i, file := range videoFiles {
		videoIds[i] = extractVideoID(file)
	}

	//update video inventory table with the found video IDs
	if err := library.RefreshVideoInventory(videoIds); err != nil {
		return err
	}

	return nil

}

func createDownloadArchiveFile(db *sql.DB, workingDir string) error {
	// Implement the logic to create the download archive file
	var tables = []string{"video_inventory", "video_unwanted", "video_unavailable"}
	videoIds := []string{}
	for _, table := range tables {
		rows, err := db.Query(fmt.Sprintf("SELECT id FROM %s", table))
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var videoID string
			if err := rows.Scan(&videoID); err != nil {
				return err
			}
			videoIds = append(videoIds, videoID)
		}
		if err := rows.Err(); err != nil {
			return err
		}
	}
	return nil
}

type DownloadVideosCreator struct {
	// Inject interfaces here (e.g., database or API client)
}

func (d *DownloadVideosCreator) Execute(library *library.Library, libraryDir string) error {
	err := updateVideoInventory(library, libraryDir)
	if err != nil {
		return err
	}
	//TODO create download archive file after updating video inventory
	// workingDir := filepath.Dir(dbPath)
	// err = createDownloadArchiveFile(db, workingDir)
	// if err != nil {
	// 	return err
	// }
	return nil
}
