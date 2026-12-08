package usecase

import "database/sql"

// updateVideoInventory scans the given library directory for video files and updates the video inventory table
func updateVideoInventory(libraryDir string, db *sql.DB) error {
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
	for _, videoID := range videoIds {
		_, err := db.Exec("INSERT INTO video_inventory (video_id, service) VALUES (?) ON CONFLICT(video_id) DO NOTHING", videoID, "youtube")
		if err != nil {
			return err
		}
	}

	return nil

}

type DownloadVideosCreator struct {
	// Inject interfaces here (e.g., database or API client)
}

func (d *DownloadVideosCreator) Execute(batchFilePath, libraryDir string, db *sql.DB) error {
	err := updateVideoInventory(libraryDir, db)
	if err != nil {
		return err
	}

	return nil
}
