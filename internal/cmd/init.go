package cmd

import (
	"fmt"

	"github.com/sourcecodemage/yt-dl-utils/internal/usecase"
)

// InitCmd defines the flags and positional arguments for the init command.
type InitCmd struct {
	//RootDir string `arg:"" help:"Path to the root directory" required:"" default:"."`
}

// Run is automatically invoked by Kong when the init command is selected.
func (cmd *InitCmd) Run(cli *CLI) error {

	fmt.Println("Create Init command selected.")
	creator := &usecase.InitCreator{}
	if err := creator.Execute(usecase.InitConfig{
		BackupDir:     cli.BackupDir,
		MediaCoverDir: cli.MediaCoverDir,
		LogDir:        cli.LogDir,
		DownloadsDir:  cli.DownloadsDir,
		TempDir:       cli.TempDir,
		SeedDir:       cli.SeedDir,
		MarkerFile:    cli.MarkerFile,
	}); err != nil {
		return fmt.Errorf("init: %w", err)
	}
	fmt.Println("init command completed successfully.")
	return nil
}
