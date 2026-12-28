package usecase

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"os"

	"github.com/sourcecodemage/yt-dl-utils/internal/config"
	"github.com/sourcecodemage/yt-dl-utils/internal/errs"
)

type InitConfig struct {
	BackupDir      string
	ConfigFilePath string
	DownloadsDir   string
	LogDir         string
	MarkerFile     string
	MediaCoverDir  string
	SeedDir        string
	TempDir        string
}

func initializeApplication(g InitConfig) error {

	if err := os.MkdirAll(g.BackupDir, 0755); err != nil {
		return fmt.Errorf("failed to create subdirectory %w", errs.Wrap(err, slog.String("BackupDir", g.BackupDir)))
	}
	if err := os.MkdirAll(g.DownloadsDir, 0755); err != nil {
		return fmt.Errorf("failed to create downloads directory %s: %w", g.DownloadsDir, err)
	}
	if err := os.MkdirAll(g.LogDir, 0755); err != nil {
		return fmt.Errorf("failed to create log directory %s: %w", g.LogDir, err)
	}
	if err := os.MkdirAll(g.SeedDir, 0755); err != nil {
		return fmt.Errorf("failed to create temp directory %s: %w", g.SeedDir, err)
	}
	if err := os.MkdirAll(g.TempDir, 0755); err != nil {
		return fmt.Errorf("failed to create temp directory %s: %w", g.TempDir, err)
	}

	if _, err := os.Stat(g.ConfigFilePath); os.IsNotExist(err) {
		f, err := os.Create(g.ConfigFilePath)
		if err != nil {
			return fmt.Errorf("failed to create config file %w", errs.Wrap(err, slog.String("ConfigFilePath", g.ConfigFilePath)))
		}
		defer f.Close()
		data, err := json.MarshalIndent(config.DefaultConfigFile(), "", "  ")
		if err != nil {
			return fmt.Errorf("marshal default config: %w", errs.Wrap(err))
		}
		data = append(data, '\n')

		if _, err := f.Write(data); err != nil {
			return fmt.Errorf("write default config: %w", errs.Wrap(err))
		}

		_, err = f.WriteString("\n// LibraryDir: \"enter library directory path here\"\n")
		if err != nil {
			return fmt.Errorf("write comment to default config file: %w", errs.Wrap(err))
		}

	} else if err != nil {
		return fmt.Errorf("failed to stat config file: %w", errs.Wrap(err, slog.String("ConfigFilePath", g.ConfigFilePath)))
	}

	if _, err := os.Create(g.MarkerFile); err != nil {
		return fmt.Errorf("failed to create marker file %s: %w", g.MarkerFile, err)
	}

	return nil

}

type InitCreator struct {
	// Inject interfaces here (e.g., database or API client)
}

func (u *InitCreator) Execute(g InitConfig) error {

	if err := initializeApplication(g); err != nil {
		return err
	}
	return nil
}
