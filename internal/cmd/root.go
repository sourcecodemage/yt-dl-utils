package cmd

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/alecthomas/kong"
	"github.com/sourcecodemage/yt-dl-utils/internal/errs"
	"github.com/sourcecodemage/yt-dl-utils/internal/library"
	"github.com/sourcecodemage/yt-dl-utils/internal/log"
	"github.com/sourcecodemage/yt-dl-utils/internal/ytdlp"
)

type Globals struct {
	AppHomeDir             string          `help:"Path to the application home directory."`
	BackupDir              string          `help:"Path to the backup directory."`
	BatchFile              string          `help:"Path to file containing youtube video urls."`
	ChannelInventoryFile   string          `help:"Path to file containing list of youtube channel urls."`
	ChannelUnavailableFile string          `help:"Path to file containing list of unavailable youtube channel urls."`
	Config                 kong.ConfigFlag `short:"c" help:"Path to configuration file."`
	ConsoleLevel           string          `help:"Console Logging level (e.g., debug, info, warn, error)." default:"info"`
	CookiesFile            string          `help:"Path to file containing netscape formatted cookies for youtube authorization."`
	CookiesFromBrowserDir  string          `help:"Path to Firefox user profile to source youtube authentication cookies from."`
	DownloadArchiveFile    string          `help:"Path to download archive file."`
	DownloadsDir           string          `help:"Path to the directory for downloaded videos before they are moved to the library."`
	FfmpegFile             string          `help:"Path to ffmpeg binary for video and audio processing."`
	FileLevel              string          `help:"File Logging level (e.g., debug, info, warn, error)." default:"info"`
	Library                library.Library `kong:"-" help:"The youtube library instance."`
	LibraryDir             string          `help:"Path to the youtube library root directory."`
	LibraryName            string          `help:"Name of the youtube library."`
	ListDir                string          `help:"Path to the youtube lists folder."`
	LogDir                 string          `help:"Path to the youtube log directory."`
	logFd                  *os.File        `help:"File descriptor for the log file."`
	MarkerFile             string          `help:"Path to the marker file."`
	MediaCoverDir          string          `help:"Path to the media cover directory."`
	SeedDir                string          `help:"Path to the seed data directory."`
	TempDir                string          `help:"Path to the temporary directory for working files."`
	Verbose                bool            `help:"Include debugging messages in output." default:"false"`
	VideoBlacklistFile     string          `help:"Path to file containing list of unwanted youtube video ids."`
	VideoInventoryFile     string          `help:"Path to the youtube library inventory file."`
	VideoUnavailableFile   string          `help:"Path to file containing list of unavailable youtube video ids."`
	Ytdlp                  ytdlp.Ytdlp     `kong:"-" help:"Configuration for yt-dlp."`
	YtDlpDir               string          `help:"Path to the yt-dlp working directory."`
	YtdlpFile              string          `help:"Path to yt-dlp binary for downloading videos and metadata."`
	YtdlpWorkDir           string          `help:"Path to the directory containing the yt-dlp working files."`
}

type CLI struct {
	Globals                 `embed:""`
	CreateNFO               CreateNFOCmd               `cmd:"" help:"Create NFO files for videos and shows from info.json data."`
	DownloadVideos          DownloadVideosCmd          `cmd:"" help:"Download youtube videos and their metadata to the DstDir"`
	DownloadVideoMetadata   DownloadVideoMetadataCmd   `cmd:"" help:"Downloads youtube video metadata."`
	DownloadChannelMetadata DownloadChannelMetadataCmd `cmd:"" help:"Downloads youtube channel metadata."`
	Init                    InitCmd                    `cmd:"" help:"Initializes working directory and creates database"`
	Version                 VersionCmd                 `cmd:"" help:"Print the version."`
	RenameVideoFiles        RenameVideoFilesCmd        `cmd:"" help:"Rename video files according to standard format and metadata in info.json file."`
}

// AfterApply runs after flags/config are populated into Globals.
func (g *Globals) AfterApply(ctx *kong.Context) error {
	var userHomeDir string
	var err error
	if g.AppHomeDir == "" {
		if userHomeDir, err = os.UserHomeDir(); err != nil {
			return fmt.Errorf("resolve user home dir: %w", err)
		}
		g.AppHomeDir = filepath.Join(userHomeDir, ".yt-dl-utils")
	}

	if err != nil {
		return fmt.Errorf("resolve user home dir: %w", err)
	}

	g.MarkerFile = filepath.Join(g.AppHomeDir, ".initialized")
	g.Library = library.Library{}
	g.BackupDir = filepath.Join(g.AppHomeDir, "backups")
	g.MediaCoverDir = filepath.Join(g.AppHomeDir, "mediacover")
	g.LogDir = filepath.Join(g.AppHomeDir, "logs")
	g.TempDir = filepath.Join(g.AppHomeDir, "temp")
	g.DownloadsDir = filepath.Join(g.TempDir, "downloads")
	g.SeedDir = filepath.Join(g.AppHomeDir, "seed")

	if ctx.Command() == "init" {
		return nil
	}

	// Check if the marker file already exists
	if _, err := os.Stat(g.MarkerFile); err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			// Unexpected permission or filesystem error
			return fmt.Errorf("failed to check initialization status: %w", err)
		} else {
			fmt.Errorf("Run 'yt-dl-utils init' to initialize. Check for marker file: %w", errs.Wrap(err, slog.String("MarkerFile", g.MarkerFile)))
		}
	}

	if err = g.Library.New(g.AppHomeDir, g.LibraryDir); err != nil {
		return fmt.Errorf("AfterApply: AppHomeDir %s, LibraryDir %s: %w", g.AppHomeDir, g.LibraryDir, err)
	}

	// Load seed data into the library if necessary
	if err := g.Library.LoadSeedData(g.SeedDir); err != nil {
		return fmt.Errorf("AfterApply: load seed data: %w", err)
	}

	g.Ytdlp = ytdlp.Ytdlp{}
	if err := g.Ytdlp.New(g.YtdlpFile, g.FfmpegFile, g.AppHomeDir, g.DownloadsDir, g.TempDir); err != nil {
		return fmt.Errorf("failed to initialize yt-dlp: %w", err)
	}

	if err := g.Ytdlp.Update(); err != nil {
		return fmt.Errorf("AfterApply: %w", err)
	}

	logFile, err := log.Init(g.ConsoleLevel, g.FileLevel, filepath.Join(g.LogDir, "yt-dl-utils.log"))
	if err != nil {
		return fmt.Errorf("failed to initialize logging: %w", err)
	}
	g.logFd = logFile

	return nil
}

func (g *Globals) AfterRun() error {
	if g.logFd != nil {
		return g.logFd.Close()
	}
	return nil
}
