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
		loc, _ := time.LoadLocation("America/Denver")
		uploadTime, err := time.ParseInLocation("20060102", videoInfoJson.Upload_date, loc)
		if err != nil {
			return fmt.Errorf("Error parsing date: %v", err)
		}

		// Calculate new base name and path since that will be the same for all files except for the extension.  'library_dir/channel [channel id]/title [video id]'
		sanitizedChannelName := sanitizeFilename(videoInfoJson.Channel, false, nil)
		sanitizedChannelId := sanitizeFilename(videoInfoJson.Channel_id, false, new(true))
		sanitizedVideoTitle := sanitizeFilename(videoInfoJson.Title, false, nil)
		sanitizedVideoId := sanitizeFilename(videoInfoJson.Id, false, new(true))

		var dsCommonPath = filepath.Join(dst_dir, fmt.Sprintf("%s [%s]", sanitizedChannelName, sanitizedChannelId), fmt.Sprintf("%s [%s]", sanitizedVideoTitle, sanitizedVideoId))

		// rename the info.json file
		newInfoJsonFilePath := dsCommonPath + ".info.json"
		_, err = os.Stat(newInfoJsonFilePath)
		if err == nil && !force {
			fmt.Printf("Info.json file %s already exists and force is not set. Skipping...\n", newInfoJsonFilePath)
			continue

		} else if err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		} else {
			err = os.Rename(infoJsonFile, newInfoJsonFilePath)
			if err != nil {
				return fmt.Errorf("Error renaming infojson file '%s' to '%s': %v\n", infoJsonFile, newInfoJsonFilePath, err)
			}
			fmt.Printf("%s renamed to %s\n", infoJsonFile, newInfoJsonFilePath)
			err = os.Chtimes(newInfoJsonFilePath, uploadTime, uploadTime)
			if err != nil {
				return fmt.Errorf("Error changing infojson mtime file %s.: %v\n", newInfoJsonFilePath, err)
			}
		}

		// rename the video file
		newVideoFilePath := dsCommonPath + ".mkv"
		_, err = os.Stat(newVideoFilePath)
		if err == nil && !force {
			fmt.Printf("Video file %s already exists and force is not set. Skipping...\n", newVideoFilePath)
			continue

		} else if err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		} else {
			err = os.Rename(videoFilePath, newVideoFilePath)
			if err != nil {
				return fmt.Errorf("Error renaming video file '%s' to '%s': %v\n", videoFilePath, newVideoFilePath, err)
			}
			fmt.Printf("%s renamed to %s\n", videoFilePath, newVideoFilePath)
			err = os.Chtimes(newVideoFilePath, time.Time{}, uploadTime)
			if err != nil {
				return fmt.Errorf("Error changing infojson mtime file %s.: %v\n", newVideoFilePath, err)
			}
		}

		// rename the video thumbnail file
		if videoThumbnailFileExists {
			newThumbnailFilePath := dsCommonPath + ".jpg"
			_, err = os.Stat(newThumbnailFilePath)
			if err == nil && !force {
				fmt.Printf("Video thumbnail file %s already exists and force is not set. Skipping...\n", newThumbnailFilePath)
				continue

			} else if err != nil && !errors.Is(err, os.ErrNotExist) {
				return err
			} else {
				err = os.Rename(videoThumbnailFilePath, newThumbnailFilePath)
				if err != nil {
					return fmt.Errorf("Error renaming video thumbnail file '%s' to '%s': %v\n", videoThumbnailFilePath, newThumbnailFilePath, err)
				}
				fmt.Printf("%s renamed to %s\n", videoThumbnailFilePath, newThumbnailFilePath)
				err = os.Chtimes(newThumbnailFilePath, time.Time{}, uploadTime)
				if err != nil {
					return fmt.Errorf("Error changing video thumbnail mtime file %s.: %v\n", newThumbnailFilePath, err)
				}
			}

		}

		// rename the video nfo file
		if videoNfoFileExists {
			newVideoNfoFilePath := dsCommonPath + ".nfo"
			_, err = os.Stat(newVideoNfoFilePath)
			if err == nil && !force {
				fmt.Printf("Video nfo file %s already exists and force is not set. Skipping...\n", newVideoNfoFilePath)
				continue

			} else if err != nil && !errors.Is(err, os.ErrNotExist) {
				return err
			} else {
				err = os.Rename(videoNfoFilePath, newVideoNfoFilePath)
				if err != nil {
					return fmt.Errorf("Error renaming video nfo file '%s' to '%s': %v\n", videoNfoFilePath, newVideoNfoFilePath, err)
				}
				fmt.Printf("%s renamed to %s\n", videoNfoFilePath, newVideoNfoFilePath)
				err = os.Chtimes(newVideoNfoFilePath, time.Time{}, uploadTime)
				if err != nil {
					return fmt.Errorf("Error changing infojson mtime file %s.: %v\n", newVideoNfoFilePath, err)
				}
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
