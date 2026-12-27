package cmd

import (
	"fmt"
	"log/slog"

	"github.com/sourcecodemage/yt-dl-utils/internal/config"
	"github.com/sourcecodemage/yt-dl-utils/internal/usecase"
)

// CreateUserCmd defines the flags and positional arguments for `my-cli create-user`.
type RenameVideoFilesCmd struct {
	SrcDir string `name:"src-dir" help:"Path to the root directory. Defaults to home_dir from the configuration."`
	DstDir string `arg:"" help:"Path to the destination directory for renamed files." optional:"" default:""`
	Force  bool   `help:"Force overwrite of existing NFO files"`
}

// Run is automatically invoked by Kong when the rename-files command is selected.
func (r *RenameVideoFilesCmd) Run(cli *CLI, config *config.Config) error {
	if r.SrcDir == "" {
		r.SrcDir = config.LibraryDir
	}
	if r.SrcDir == "" {
		return fmt.Errorf("Rename files: --src-dir not provided and home_dir is not set")
	}
	if cli.Verbose {
		slog.Info(fmt.Sprintf("Renaming video files in library %s with destination set to %s. Force overwrite is set to %v\n", r.SrcDir, r.DstDir, r.Force))
	}

	slog.Info("RenameVideoFiles command selected.")
	creator := &usecase.RenameVideoFilesCreator{}
	if err := creator.Execute(r.SrcDir, r.DstDir, r.Force); err != nil {
		return fmt.Errorf("Rename files: %w", err)
	}
	slog.Info("rename video file command completed successfully.")
	return nil
}
