package cmd

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/alecthomas/kong"
	"github.com/sourcecodemage/yt-dl-utils/internal/library"
	"github.com/sourcecodemage/yt-dl-utils/internal/log"
	"github.com/sourcecodemage/yt-dl-utils/internal/ytdlp"
)

type Globals struct {
	BatchFile              string          `help:"Path to file containing youtube video urls."`
	ChannelInventoryFile   string          `help:"Path to file containing list of youtube channel urls."`
	ChannelUnavailableFile string          `help:"Path to file containing list of unavailable youtube channel urls."`
	Config                 kong.ConfigFlag `short:"c" help:"Path to configuration file."`
	CookiesFile            string          `help:"Path to file containing netscape formatted cookies for youtube authorization."`
	CookiesFromBrowserDir  string          `help:"Path to Firefox user profile to source youtube authentication cookies from."`
	DownloadArchiveFile    string          `help:"Path to download archive file."`
	FfmpegFile             string          `help:"Path to ffmpeg binary for video and audio processing."`
	Library                library.Library `kong:"-" help:"The youtube library instance."`
	LibraryDir             string          `help:"Path to the youtube library root directory."`
	LibraryName            string          `help:"Name of the youtube library."`
	ConsoleLevel           string          `help:"Console Logging level (e.g., debug, info, warn, error)." default:"info"`
	FileLevel              string          `help:"File Logging level (e.g., debug, info, warn, error)." default:"info"`
	VideoInventoryFile     string          `help:"Path to the youtube library inventory file."`
	ListDir                string          `help:"Path to the youtube lists folder."`
	logFd                  *os.File        `help:"File descriptor for the log file."`
	LogDir                 string          `help:"Path to the youtube log directory."`
	TempDir                string          `help:"Path to the temporary directory for downloads."`
	VideoBlacklistFile     string          `help:"Path to file containing list of unwanted youtube video ids."`
	VideoUnavailableFile   string          `help:"Path to file containing list of unavailable youtube video ids."`
	YtdlpFile              string          `help:"Path to yt-dlp binary for downloading videos and metadata."`
	YtdlpWorkDir           string          `help:"Path to the directory containing the yt-dlp working files."`
	Ytdlp                  ytdlp.Ytdlp     `kong:"-" help:"Configuration for yt-dlp."`
	Verbose                bool            `help:"Include debugging messages in output." default:"false"`
	BackupDir              string          `help:"Path to the backup directory."`
	MediaCoverDir          string          `help:"Path to the media cover directory."`
	YtDlpDir               string          `help:"Path to the yt-dlp working directory."`
}

type CLI struct {
	Globals                 `embed:""`
	CreateNFO               CreateNFOCmd               `cmd:"" help:"Create NFO files for videos and shows from info.json data."`
	DownloadVideos          DownloadVideosCmd          `cmd:"" help:"Download youtube videos and their metadata to the DstDir"`
	DownloadVideoMetadata   DownloadVideoMetadataCmd   `cmd:"" help:"Downloads youtube video metadata."`
	DownloadChannelMetadata DownloadChannelMetadataCmd `cmd:"" help:"Downloads youtube channel metadata."`
	Version                 VersionCmd                 `cmd:"" help:"Print the version."`
	RenameVideoFiles        RenameVideoFilesCmd        `cmd:"" help:"Rename video files according to standard format and metadata in info.json file."`
}

// AfterApply runs after flags/config are populated into Globals.
func (g *Globals) AfterApply(ctx *kong.Context) error {

	exe, err := os.Executable()
	if err != nil {
		return fmt.Errorf("resolve config dir: %w", err)
	}
	appHomeDir := filepath.Dir(exe)
	configDir := filepath.Join(appHomeDir, "config")
	libraryName := filepath.Base(g.LibraryDir)
	markerFile := filepath.Join(configDir, libraryName+".initialized")
	g.Library = library.Library{}
	if err = g.Library.New(configDir, g.LibraryDir, libraryName); err != nil {
		return fmt.Errorf("AfterApply: configDir %s, g.LibraryDir %s, libraryName %s: %w", configDir, g.LibraryDir, libraryName, err)
	}
	g.BackupDir = filepath.Join(configDir, "backups")
	if err := os.MkdirAll(g.BackupDir, 0755); err != nil {
		return fmt.Errorf("failed to create subdirectory %s: %w", g.BackupDir, err)
	}
	g.MediaCoverDir = filepath.Join(configDir, "mediacover")
	if err := os.MkdirAll(g.MediaCoverDir, 0755); err != nil {
		return fmt.Errorf("failed to create media cover directory %s: %w", g.MediaCoverDir, err)
	}
	g.LogDir = filepath.Join(configDir, "logs")
	if err := os.MkdirAll(g.LogDir, 0755); err != nil {
		return fmt.Errorf("failed to create log directory %s: %w", g.LogDir, err)
	}
	g.YtDlpDir = filepath.Join(configDir, "yt-dlp")
	if err := os.MkdirAll(g.YtDlpDir, 0755); err != nil {
		return fmt.Errorf("failed to create yt-dlp directory %s: %w", g.YtDlpDir, err)
	}

	g.Ytdlp = ytdlp.Ytdlp{}
	if err := g.Ytdlp.New(g.YtdlpFile, g.YtDlpDir, g.FfmpegFile); err != nil {
		return fmt.Errorf("failed to initialize yt-dlp: %w", err)
	}
	if err := g.Ytdlp.Update(); err != nil {
		return fmt.Errorf("AfterApply: %w", err)
	}

	logFile, err := log.Init(g.ConsoleLevel, g.FileLevel, filepath.Join(g.LogDir, libraryName+".log"))
	if err != nil {
		return fmt.Errorf("failed to initialize logging: %w", err)
	}
	g.logFd = logFile

	// Check if the marker file already exists
	if _, err := os.Stat(markerFile); err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			// Unexpected permission or filesystem error
			return fmt.Errorf("failed to check initialization status: %w", err)
		} else {
			// Write the marker file only after setup succeeds
			if err := os.WriteFile(markerFile, []byte("initialized\n"), 0644); err != nil {
				return fmt.Errorf("failed to write initialization marker: %w", err)
			}
		}
	}
	return nil
}

func (g *Globals) AfterRun() error {
	if g.logFd != nil {
		return g.logFd.Close()
	}
	return nil
}
