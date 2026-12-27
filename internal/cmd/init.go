package cmd

import (
	"fmt"

	"github.com/sourcecodemage/yt-dl-utils/internal/config"
	"github.com/sourcecodemage/yt-dl-utils/internal/usecase"
)

// InitCmd defines the flags and positional arguments for the init command.
type InitCmd struct {
	//RootDir string `arg:"" help:"Path to the root directory" required:"" default:"."`
}

// Run is automatically invoked by Kong when the init command is selected.
func (cmd *InitCmd) Run(c *config.Config) error {

	fmt.Println("Init command selected.")
	creator := &usecase.InitCreator{}
	if err := creator.Execute(usecase.InitConfig{
		BackupDir:      c.BackupDir,
		ConfigFilePath: c.ConfigFilePath,
		DownloadsDir:   c.DownloadsDir,
		LogDir:         c.LogDir,
		MarkerFile:     c.MarkerFile,
		SeedDir:        c.SeedDir,
		TempDir:        c.TempDir,
	}); err != nil {
		return fmt.Errorf("init: %w", err)
	}
	fmt.Println("init command completed successfully.")
	return nil
}
