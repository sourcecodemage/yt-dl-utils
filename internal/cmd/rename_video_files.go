package cmd

import (
	"fmt"
	"github.com/sourcecodemage/yt-dl-utils/internal/usecase"
)

// CreateUserCmd defines the flags and positional arguments for `my-cli create-user`.
type RenameVideoFilesCmd struct {
	SrcDir string `arg:"" help:"Path to the root directory"`
	DstDir string `arg:"" help:"Path to the destination directory for renamed files."`
	Force  bool   `help:"Force overwrite of existing NFO files"`
}

// Run is automatically invoked by Kong when the rename-files command is selected.
func (r *RenameVideoFilesCmd) Run(globals *Globals) error {
	if globals.Verbose {
		fmt.Printf("Renaming video files in library %s with destination set to %s. Force overwrite is set to %v\n", r.SrcDir, r.DstDir, r.Force)
	}

	fmt.Println("RenameVideoFiles command selected.")
	creator := &usecase.RenameVideoFilesCreator{}
	if err := creator.Execute(r.SrcDir, r.DstDir, r.Force); err != nil {
		return fmt.Errorf("Rename files: %w", err)
	}
	fmt.Println("rename video file command completed successfully.")
	return nil
}
