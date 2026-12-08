package usecase

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// renameVideoFiles recursively searches src_dir and renames (if found)
// video files
// video info.json files
// video thumbnail files
// video nfo files
// Moves files to dst_dir if dst_dir is set and different than src_dir
// Changes file modified datetime to match upload date
// At least a video info.json file and video file are required for the rename to occur.

func renameVideoFile(src, dst string, uploadTime time.Time, force bool) error {
	_, err := os.Stat(dst)
	if err == nil && !force {
		fmt.Printf("File %s already exists and force is not set. Skipping...\n", dst)
		return nil
	} else if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	} else {
		fmt.Printf("Renaming file %s to %s\n", src, dst)
		// set destination directory
		dstDir := filepath.Dir(dst)

		// 2. Create the directory and any missing parents (no-op if it already exists)
		if err := os.MkdirAll(dstDir, 0755); err != nil {
			return fmt.Errorf("failed to create destination directory: %w", err)
		}

		err = os.Rename(src, dst)
		if err != nil {
			return fmt.Errorf("Error renaming file '%s' to '%s': %v\n", src, dst, err)
		}
		fmt.Printf("%s renamed to %s\n", src, dst)
		err = os.Chtimes(dst, uploadTime, uploadTime)
		if err != nil {
			return fmt.Errorf("Error changing mtime on file %s.: %v\n", dst, err)
		}
	}
	return nil
}

func renameVideoFiles(src_dir, dst_dir string, force bool) error {
	if dst_dir == "" {
		dst_dir = src_dir
	}
	if src_dir == "" {
		return fmt.Errorf("source directory cannot be empty")
	}
	// check if source directory exists
	if _, err := os.Stat(src_dir); errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("source directory does not exist: %s", src_dir)
	}
	// check if destination directory exists
	if _, err := os.Stat(dst_dir); errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("destination directory does not exist: %s", dst_dir)
	}

	// find video info json files. infojson files and matching video files are required for renaming.
	infoJsonFiles, err := findFiles(src_dir, videoInfoJsonFileRegex)
	if err != nil {
		return err
	}
	// find video files
	videoFiles, err := findFiles(src_dir, videoFileRegex)
	if err != nil {
		return err
	}

	// find video thumbnail files
	videoThumbnailFiles, err := findFiles(src_dir, videoThumbnailFileRegex)
	if err != nil {
		return err
	}

	// find video nfo files
	videoNfoFiles, err := findFiles(src_dir, videoNfoFileRegex)
	if err != nil {
		return err
	}

	// Loop over infojson files and Rename video and infojson files. Optionally move the files to the dst_dir
	for _, infoJsonFile := range infoJsonFiles {
		var (
			videoFileExists, videoThumbnailFileExists, videoNfoFileExists bool
		)

		// calculate matching video file basename
		// ext := filepath.Ext(infoJsonFile)

		videoFilePath := strings.TrimSuffix(infoJsonFile, videoInfoJsonFileExtension) + videoFileExtension
		// check if video file exists
		if slices.Contains(videoFiles, videoFilePath) {
			videoFileExists = true
		}

		// calculate matching video nfo file basename
		videoNfoFilePath := strings.TrimSuffix(infoJsonFile, videoInfoJsonFileExtension) + videoNfoFileExtension
		// check if video file exists
		if slices.Contains(videoNfoFiles, videoNfoFilePath) {
			videoNfoFileExists = true
		}

		// calculate matching video thumbnail file basename
		videoThumbnailFilePath := strings.TrimSuffix(infoJsonFile, videoInfoJsonFileExtension) + videoThumbnailFileExtension
		// check if video file exists
		if slices.Contains(videoThumbnailFiles, videoThumbnailFilePath) {
			videoThumbnailFileExists = true
		}

		// skip if video file doesn't exist
		if !videoFileExists {
			fmt.Printf("Video file for info.json %s not found. Skipping...\n", infoJsonFile)
			continue
		}

		// read the infojson file
		data, err := os.ReadFile(infoJsonFile)
		if err != nil {
			fmt.Printf("Error reading info.json file %s: %v\n", infoJsonFile, err)
			return err
		}
		if len(data) == 0 {
			fmt.Printf("Error: info.json file %s is empty\n", infoJsonFile)
			return fmt.Errorf("info.json file %s is empty", infoJsonFile)
		}

		// create a videoInfoJson struct to hold the unmarshaled data
		videoInfoJson := &videoInfoJson{}
		err = json.Unmarshal(data, &videoInfoJson)
		if err != nil {
			return err
		}

		// calculate the uploadTime for changing the file modified time and to create new files
		uploadTime, season_string, episode_string, _, err := createEpisodeTimes(videoInfoJson.Upload_date)
		if err != nil {
			return err
		}

		// Calculate new base name and path since that will be the same for all files except for the extension.  'library_dir/channel [channel id]/title [video id]'
		sanitizedChannelName := sanitizeFilename(videoInfoJson.Channel, false, nil)
		sanitizedChannelId := sanitizeFilename(videoInfoJson.Channel_id, false, new(true))
		sanitizedVideoTitle := sanitizeFilename(videoInfoJson.Title, false, nil)
		sanitizedVideoId := sanitizeFilename(videoInfoJson.Id, false, new(true))

		// "%(channel)s [%(channel_id)s]/Season %(upload_date>%Y)s/%(channel)s - S%(upload_date>%Y)sE%(upload_date>%m%d)s%(timestamp>%H%M%S)s - %(title)s [%(id)s].%(ext)s"
		channelDirectoryName := fmt.Sprintf("%s [%s]", sanitizedChannelName, sanitizedChannelId)
		seasonDirectoryName := fmt.Sprintf("Season %s", season_string)
		videoFilenameStem := fmt.Sprintf("%s - S%sE%s - %s [%s]", sanitizedChannelName, season_string, episode_string, sanitizedVideoTitle, sanitizedVideoId)

		var dsCommonPath = filepath.Join(dst_dir, channelDirectoryName, seasonDirectoryName, videoFilenameStem)

		// rename the info.json file
		newInfoJsonFilePath := dsCommonPath + ".info.json"
		err = renameVideoFile(infoJsonFile, newInfoJsonFilePath, uploadTime, force)
		if err != nil {
			return err
		}

		// rename the video file
		newVideoFilePath := dsCommonPath + ".mkv"
		err = renameVideoFile(videoFilePath, newVideoFilePath, uploadTime, force)
		if err != nil {
			return err
		}

		// rename the video thumbnail file
		if videoThumbnailFileExists {
			newThumbnailFilePath := dsCommonPath + ".jpg"
			err = renameVideoFile(videoThumbnailFilePath, newThumbnailFilePath, uploadTime, force)
			if err != nil {
				return err
			}
		}

		// rename the video nfo file
		if videoNfoFileExists {
			newVideoNfoFilePath := dsCommonPath + ".nfo"
			err = renameVideoFile(videoNfoFilePath, newVideoNfoFilePath, uploadTime, force)
			if err != nil {
				return err
			}

		}

	}
	return nil
}

type RenameVideoFilesCreator struct {
	// Inject interfaces here (e.g., database or API client)
}

func (r *RenameVideoFilesCreator) Execute(src_dir string, dst_dir string, force bool) error {
	err := renameVideoFiles(src_dir, dst_dir, force)
	if err != nil {
		return fmt.Errorf("Error renaming video files: %s", err)
	}
	fmt.Println("RenameVideoFiles command completed successfully.")
	return nil
}
