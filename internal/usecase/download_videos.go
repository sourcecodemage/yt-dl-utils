package usecase

import (
	"fmt"
	"os"

	"bufio"

	"github.com/sourcecodemage/yt-dl-utils/internal/common"
	"github.com/sourcecodemage/yt-dl-utils/internal/library"
	"github.com/sourcecodemage/yt-dl-utils/internal/ytdlp"
)

// updateVideoInventory scans the given library directory for video files and updates the video inventory table
func updateChannelInventory(l *library.Library) error {
	// find channel directories
	minDepth := 1
	maxDepth := 1
	channelDirectories := []string{}
	if err := common.FindDirectories(l.LibraryPath, minDepth, maxDepth, common.ChannelDirectoryRegex, &channelDirectories); err != nil {
		return err
	}
	channelIds := make([]string, len(channelDirectories))
	for i, directory := range channelDirectories {
		channelIds[i] = common.ExtractChannelID(directory)
	}

	//update video inventory table with the found video IDs
	if err := l.RefreshChannelInventory(channelIds); err != nil {
		return err
	}
	return nil
}

// updateVideoInventory scans the given library directory for video files and updates the video inventory table
func updateVideoInventory(l *library.Library) error {
	// find video files
	videoFiles, err := common.FindFiles(l.LibraryPath, common.VideoFileRegex)
	if err != nil {
		return err
	}
	videoIds := make([]string, len(videoFiles))
	for i, file := range videoFiles {
		videoIds[i] = common.ExtractVideoID(file)
	}

	//update video inventory table with the found video IDs
	if err := l.RefreshVideoInventory(videoIds); err != nil {
		return err
	}
	return nil
}

func createDownloadArchiveFile(l library.Library, y ytdlp.Ytdlp) error {
	// Implement the logic to create the download archive file
	videoRecords := []common.VideoRecord{}
	if err := l.GetVideoInventory(&videoRecords); err != nil {
		return err
	}
	if err := l.GetVideoUnavailable(&videoRecords); err != nil {
		return err
	}
	if err := l.GetVideoUnwanted(&videoRecords); err != nil {
		return err
	}

	// create the download archive file based on the video records
	downloadArchiveFile, err := os.OpenFile(y.YtdlpDownloadArchiveFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND|os.O_TRUNC, 0644)
	if err != nil {
		return err
	}
	defer downloadArchiveFile.Close()
	writer := bufio.NewWriter(downloadArchiveFile)
	for _, videoRecord := range videoRecords {
		if _, err := fmt.Fprintf(writer, "%s %s\n", videoRecord.Service, videoRecord.Id); err != nil {
			return err
		}
	}
	return writer.Flush()

}

func createVideoBatchFile(l library.Library, y ytdlp.Ytdlp) error {
	// Implement the logic to create the video batch file
	batchFile, err := os.OpenFile(y.YtdlpBatchFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND|os.O_TRUNC, 0644)
	if err != nil {
		return err
	}
	defer batchFile.Close()
	writer := bufio.NewWriter(batchFile)
	videoUrls := []string{}
	if err := l.GetVideoWanted(&videoUrls); err != nil {
		return err
	}
	for _, videoUrl := range videoUrls {
		if _, err := fmt.Fprintf(writer, "%s\n", videoUrl); err != nil {
			return err
		}
	}

	return writer.Flush()
}

func createChannelBatchFile(l library.Library, y ytdlp.Ytdlp) error {
	// Implement the logic to create the video batch file
	batchFile, err := os.OpenFile(y.YtdlpChannelBatchFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND|os.O_TRUNC, 0644)
	if err != nil {
		return err
	}
	defer batchFile.Close()
	writer := bufio.NewWriter(batchFile)
	channelIds := []string{}
	if err := l.GetChannelWanted(&channelIds); err != nil {
		return err
	}
	for _, channelId := range channelIds {
		if _, err := fmt.Fprintf(writer, "https://www.youtube.com/channel/%s\n", channelId); err != nil {
			return err
		}
	}

	return writer.Flush()
}

type DownloadVideosCreator struct {
	// Inject interfaces here (e.g., database or API client)
}

func (d *DownloadVideosCreator) Execute(l library.Library, y ytdlp.Ytdlp) error {
	if err := updateVideoInventory(&l); err != nil {
		return err
	}

	if err := createDownloadArchiveFile(l, y); err != nil {
		return err
	}

	if err := createVideoBatchFile(l, y); err != nil {
		return err
	}

	if err := y.DownloadVideos(&l); err != nil {
		return err
	}

	// rename downloaded video files
	if err := renameVideoFiles(l.LibraryPath, l.LibraryPath, false); err != nil {
		return err
	}

	if err := createEpisodeNfoFiles(l.LibraryPath); err != nil {
		return err
	}

	if err := updateChannelInventory(&l); err != nil {
		return err
	}

	if err := createChannelBatchFile(l, y); err != nil {
		return err
	}

	if err := y.DownloadChannelMetadata(&l); err != nil {
		return err
	}

	if err := createShowNfoFiles(l.LibraryPath); err != nil {
		return err
	}
	if err := createShowThumbnailFiles(l.LibraryPath); err != nil {
		return err
	}

	return nil
}
