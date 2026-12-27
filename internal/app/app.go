package app

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/alecthomas/kong"
	"github.com/go-playground/validator/v10"
	"github.com/sourcecodemage/yt-dl-utils/internal/config"
	"github.com/sourcecodemage/yt-dl-utils/internal/errs"
	"github.com/sourcecodemage/yt-dl-utils/internal/library"
	"github.com/sourcecodemage/yt-dl-utils/internal/log"
	"github.com/sourcecodemage/yt-dl-utils/internal/ytdlp"
)

type App struct {
	Config *config.Config
	ctx    *kong.Context
}

func NewApp(config *config.Config, ctx *kong.Context) *App {
	return &App{
		Config: config,
		ctx:    ctx,
	}
}

func (app *App) Initialize() error {
	var userHomeDir string
	var err error
	if app.Config.AppHomeDir == "" {
		if userHomeDir, err = os.UserHomeDir(); err != nil {
			return fmt.Errorf("resolve user home dir: %w", err)
		}
		app.Config.AppHomeDir = filepath.Join(userHomeDir, ".yt-dl-utils")
	}

	if err != nil {
		return fmt.Errorf("resolve user home dir: %w", err)
	}

	app.Config.MarkerFile = filepath.Join(app.Config.AppHomeDir, ".initialized")
	app.Config.Library = library.Library{}
	app.Config.BackupDir = filepath.Join(app.Config.AppHomeDir, "backups")
	app.Config.LogDir = filepath.Join(app.Config.AppHomeDir, "logs")
	app.Config.TempDir = filepath.Join(app.Config.AppHomeDir, "temp")
	app.Config.DownloadsDir = filepath.Join(app.Config.TempDir, "downloads")
	app.Config.SeedDir = filepath.Join(app.Config.AppHomeDir, "seed")
	app.Config.ConfigFilePath = filepath.Join(app.Config.AppHomeDir, "config.json")

	if app.ctx.Command() == "init" {
		return nil
	}

	// Check if the marker file already exists
	if _, err := os.Stat(app.Config.MarkerFile); err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			// Unexpected permission or filesystem error
			return fmt.Errorf("failed to check initialization status: %w", err)
		} else {
			return fmt.Errorf("Run 'yt-dl-utils init' to initialize. Check for marker file: %w", errs.Wrap(err, slog.String("MarkerFile", app.Config.MarkerFile)))
		}
	}

	logFile, err := log.AddFileHandler(slog.Default(), app.Config.FileLogLevel, filepath.Join(app.Config.LogDir, "yt-dl-utils.log"))
	if err != nil {
		return fmt.Errorf("failed to add file handler: %w", err)
	}
	app.Config.LogFd = logFile

	if _, err := os.Stat(app.Config.ConfigFilePath); os.IsNotExist(err) {
		return fmt.Errorf("config file does not exist: %w", errs.Wrap(err, slog.String("ConfigFilePath", app.Config.ConfigFilePath)))
	} else if err != nil {
		return fmt.Errorf("failed to stat config file: %w", errs.Wrap(err, slog.String("ConfigFilePath", app.Config.ConfigFilePath)))
	}

	if err := app.Config.LoadAppConfig(app.Config.ConfigFilePath); err != nil {
		return err
	}

	if err = app.Config.Library.New(app.Config.AppHomeDir, app.Config.LibraryDir); err != nil {
		return fmt.Errorf("Initialize: AppHomeDir %s, LibraryDir %s: %w", app.Config.AppHomeDir, app.Config.LibraryDir, err)
	}

	// Load seed data into the library if necessary
	if err := app.Config.Library.LoadSeedData(app.Config.SeedDir); err != nil {
		return fmt.Errorf("Initialize: load seed data: %w", err)
	}

	y, err := ytdlp.NewYtdlp(app.Config.YtdlpFile, app.Config.FfmpegFile, app.Config.AppHomeDir, app.Config.DownloadsDir, app.Config.TempDir)
	if err != nil {
		return fmt.Errorf("failed to initialize yt-dlp: %w", err)
	}
	app.Config.Ytdlp = *y

	if err := app.Config.Ytdlp.Update(); err != nil {
		return fmt.Errorf("Initialize appConfig: %w", err)
	}

	validate := validator.New()
	if err := validate.Struct(app.Config); err != nil {
		return fmt.Errorf("validation failed: %w", errs.Wrap(err))
	}

	return nil
}

func (app *App) Run() error {
	if err := app.ctx.Run(app.Config); err != nil {
		errs.LogFatalError(err)
		os.Exit(1)

	}
	return nil
}
