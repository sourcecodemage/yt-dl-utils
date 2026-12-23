package usecase

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/sourcecodemage/yt-dl-utils/internal/common"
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
		slog.Info(fmt.Sprintf("File %s already exists and force is not set. Skipping...\n", dst))

		return nil
	} else if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	} else {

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
	infoJsonFiles, err := common.FindFiles(src_dir, common.VideoInfoJsonFileRegex)
	if err != nil {
		return err
	}
	// find video files
	videoFiles, err := common.FindFiles(src_dir, common.VideoFileRegex)
	if err != nil {
		return err
	}

	// find video thumbnail files
	videoThumbnailFiles, err := common.FindFiles(src_dir, common.VideoThumbnailFileRegex)
	if err != nil {
		return err
	}

	// find video nfo files
	videoNfoFiles, err := common.FindFiles(src_dir, common.VideoNfoFileRegex)
	if err != nil {
		return err
	}

	fileGroups := map[string][]string{
		".mkv": videoFiles,
		".nfo": videoNfoFiles,
		".jpg": videoThumbnailFiles,
	}

	// Loop over infojson files and Rename video and infojson files. Optionally move the files to the dst_dir
	for _, infoJsonFile := range infoJsonFiles {
		videoId := common.ExtractVideoID(infoJsonFile)
		srcCommonPath := strings.Replace(infoJsonFile, ".info.json", "", 1)
		// read the infojson file
		data, err := os.ReadFile(infoJsonFile)
		if err != nil {
			return fmt.Errorf("Error reading info.json file %s: %v\n", infoJsonFile, err)
		}
		if len(data) == 0 {
			return fmt.Errorf("info.json file %s is empty", infoJsonFile)
		}

		// create a videoInfoJson struct to hold the unmarshaled data
		videoInfoJson := &videoInfoJson{}
		err = json.Unmarshal(data, &videoInfoJson)
		if err != nil {
			return fmt.Errorf("Error unmarshalling data from info.json file %s: %v", infoJsonFile, err)
		}

		// calculate the uploadTime for changing the file modified time and to create new files
		uploadTime, season_string, episode_string, _, err := common.CreateEpisodeTimes(videoInfoJson.Upload_date, videoId)
		if err != nil {
			return fmt.Errorf("Error creating episoe times. Error: %v", err)
		}

		// Calculate new base name and path since that will be the same for all files except for the extension.  'library_dir/channel [channel id]/title [video id]'
		sanitizedChannelName := common.SanitizeFilename(videoInfoJson.Channel, false, nil)
		sanitizedChannelId := common.SanitizeFilename(videoInfoJson.Channel_id, false, new(true))
		sanitizedVideoTitle := common.SanitizeFilename(videoInfoJson.Title, false, nil)
		sanitizedVideoId := common.SanitizeFilename(videoInfoJson.Id, false, new(true))

		// "%(channel)s [%(channel_id)s]/Season %(upload_date>%Y)s/%(channel)s - S%(upload_date>%Y)sE%(upload_date>%m%d)s%(timestamp>%H%M%S)s - %(title)s [%(id)s].%(ext)s"
		channelDirectoryName := fmt.Sprintf("%s [%s]", sanitizedChannelName, sanitizedChannelId)
		seasonDirectoryName := fmt.Sprintf("Season %s", season_string)
		videoFilenameStem := fmt.Sprintf("%s - S%sE%s - %s [%s]", sanitizedChannelName, season_string, episode_string, sanitizedVideoTitle, sanitizedVideoId)

		var dsCommonPath = filepath.Join(dst_dir, channelDirectoryName, seasonDirectoryName, videoFilenameStem)

		//rename the remaining files with the corresponding extensions
		for extension, fileGroup := range fileGroups {
			if slices.Contains(fileGroup, srcCommonPath+extension) {
				oldFilePath := srcCommonPath + extension
				newFilePath := dsCommonPath + extension
				slog.Info(fmt.Sprintf("Renaming file %s to %s", oldFilePath, newFilePath))
				err = renameVideoFile(oldFilePath, newFilePath, uploadTime, force)
				if err != nil {
					return fmt.Errorf("Error renaming file %s to %s: %v", oldFilePath, newFilePath, err)
				}
				slog.Info(fmt.Sprintf("Renamed file %s to %s", oldFilePath, newFilePath))
			}

			// re := regexp.MustCompile(fmt.Sprintf(`^.+\s\[%s\]%s$`, videoId, extension))
			// index := slices.IndexFunc(fileGroup, re.MatchString)
			// if index != -1 {
			// 	oldFilePath := fileGroup[index]
			// 	newFilePath := dsCommonPath + extension
			// 	slog.Info(fmt.Sprintf("Renaming file %s to %s", oldFilePath, newFilePath))
			// 	err = renameVideoFile(oldFilePath, newFilePath, uploadTime, force)
			// 	if err != nil {
			// 		return fmt.Errorf("Error renaming file %s to %s: %v", oldFilePath, newFilePath, err)
			// 	}
			// 	slog.Info(fmt.Sprintf("Renamed file %s to %s", oldFilePath, newFilePath))
			// }

		}
		// rename the info.json file
		newInfoJsonFilePath := dsCommonPath + ".info.json"
		slog.Info(fmt.Sprintf("Renaming info.json file %s to %s", infoJsonFile, newInfoJsonFilePath))
		err = renameVideoFile(infoJsonFile, newInfoJsonFilePath, uploadTime, force)
		if err != nil {
			return fmt.Errorf("error renaming info.json file %s to %s: %v", infoJsonFile, newInfoJsonFilePath, err)
		}
		slog.Info(fmt.Sprintf("Renamed info.json file %s to %s", infoJsonFile, newInfoJsonFilePath))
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
	slog.Info("RenameVideoFiles command completed successfully.")
	return nil
}
