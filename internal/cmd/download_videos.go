package cmd

import (
	"fmt"

	"github.com/sourcecodemage/yt-dl-utils/internal/config"
	"github.com/sourcecodemage/yt-dl-utils/internal/usecase"
)

// CreateUserCmd defines the flags and positional arguments for `my-cli create-user`.
type DownloadVideosCmd struct {
	// LibraryDir string `help:"Path to the youtube library directory for downloaded files." required:""`
}

// Run is automatically invoked by Kong when the create-nfo command is selected.
func (d *DownloadVideosCmd) Run(cli *CLI, config *config.Config) error {
	if cli.Verbose {
		fmt.Printf("Running DownloadVideoFiles files to library at %s.\n", config.LibraryDir)
	}

	fmt.Println("DownloadVideoFiles command selected.")
	creator := &usecase.DownloadVideosCreator{}
	if err := creator.Execute(config.Library, config.Ytdlp); err != nil {
		return fmt.Errorf("Download Video files: %w", err)
	}
	fmt.Println("DownloadVideoFiles command completed successfully.")
	return nil
}
