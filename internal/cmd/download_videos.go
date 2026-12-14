package cmd

import (
	"fmt"
	"github.com/sourcecodemage/yt-dl-utils/internal/library"
	"github.com/sourcecodemage/yt-dl-utils/internal/usecase"
)

// CreateUserCmd defines the flags and positional arguments for `my-cli create-user`.
type DownloadVideosCmd struct {
	// LibraryDir string `help:"Path to the youtube library directory for downloaded files." required:""`
}

// Run is automatically invoked by Kong when the create-nfo command is selected.
func (d *DownloadVideosCmd) Run(globals *Globals, lib *library.Library) error {
	if globals.Verbose {
		fmt.Printf("Running DownloadVideoFiles files to library at %s.\n", globals.LibraryDir)
	}

	fmt.Println("DownloadVideoFiles command selected.")
	creator := &usecase.DownloadVideosCreator{}
	if err := creator.Execute(lib, globals.LibraryDir); err != nil {
		return fmt.Errorf("Download Video files: %w", err)
	}
	fmt.Println("DownloadVideoFiles command completed successfully.")
	return nil
}
