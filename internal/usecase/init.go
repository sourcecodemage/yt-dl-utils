package usecase

import (
	"fmt"
	"os"
)

type InitConfig struct {
	BackupDir     string
	MediaCoverDir string
	LogDir        string
	DownloadsDir  string
	TempDir       string
	SeedDir       string
	MarkerFile    string
}

func initializeApplication(g InitConfig) error {

	if err := os.MkdirAll(g.BackupDir, 0755); err != nil {
		return fmt.Errorf("failed to create subdirectory %s: %w", g.BackupDir, err)
	}
	if err := os.MkdirAll(g.DownloadsDir, 0755); err != nil {
		return fmt.Errorf("failed to create downloads directory %s: %w", g.DownloadsDir, err)
	}
	if err := os.MkdirAll(g.LogDir, 0755); err != nil {
		return fmt.Errorf("failed to create log directory %s: %w", g.LogDir, err)
	}
	if err := os.MkdirAll(g.MediaCoverDir, 0755); err != nil {
		return fmt.Errorf("failed to create media cover directory %s: %w", g.MediaCoverDir, err)
	}
	if err := os.MkdirAll(g.SeedDir, 0755); err != nil {
		return fmt.Errorf("failed to create temp directory %s: %w", g.SeedDir, err)
	}
	if err := os.MkdirAll(g.TempDir, 0755); err != nil {
		return fmt.Errorf("failed to create temp directory %s: %w", g.TempDir, err)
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
