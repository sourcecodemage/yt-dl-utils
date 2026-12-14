package main

import (
	// "log"
	"errors"
	"fmt"
	"github.com/alecthomas/kong"
	"github.com/sourcecodemage/yt-dl-utils/internal/cmd"
	"github.com/sourcecodemage/yt-dl-utils/internal/library"
	"os"
	"path/filepath"
)

func setup(l *library.Library, libraryDir string) error {
	// determine the executable's directory as the application home
	exe, err := os.Executable()
	if err != nil {
		return fmt.Errorf("resolve config dir: %w", err)
	}
	appHomeDir := filepath.Dir(exe)
	configDir := filepath.Join(appHomeDir, "config")
	libraryName := filepath.Base(libraryDir)
	markerFile := filepath.Join(configDir, libraryName+".initialized")
	// Check if the marker file already exists
	if _, err := os.Stat(markerFile); err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			// Unexpected permission or filesystem error
			return fmt.Errorf("failed to check initialization status: %w", err)
		} else {

			// --- YOUR FIRST-TIME LOGIC GOES HERE ---
			fmt.Println("Running first-time setup...")

			// create subdirectories for the application
			var configSubDirs = []string{
				"backups",
				"mediacover",
				"logs",
				"yt-dlp",
			}
			for _, subdir := range configSubDirs {
				configSubDirPath := filepath.Join(configDir, subdir)
				if err := os.MkdirAll(configSubDirPath, 0755); err != nil {
					return fmt.Errorf("failed to create subdirectory %s: %w", subdir, err)
				}

				if err := os.MkdirAll(configSubDirPath, 0755); err != nil {
					return fmt.Errorf("failed to create subdirectory %s: %w", configSubDirPath, err)
				}
			}
			// Write the marker file only after setup succeeds
			if err := os.WriteFile(markerFile, []byte("initialized\n"), 0644); err != nil {
				return fmt.Errorf("failed to write initialization marker: %w", err)
			}
		}
	}
	// create the library structure this always runs
	l.New(configDir, libraryName)
	// Example: create default config, seed SQLite DB, etc.
	// ---------------------------------------

	return nil
}

// main function orchestrates the command-line interface and dispatches commands to their respective handlers.
func main() {

	cli := cmd.CLI{}
	// parse the command line
	ctx := kong.Parse(&cli,
		kong.Configuration(kong.JSON),
		kong.Name("yt-dl-utils"),
		kong.Description("A CLI wrapper to provide extra functionality to yt-dlp."),
		kong.UsageOnError(),
		kong.Bind(&cli.Globals),
	)

	// initialize first-time setup
	library := library.Library{}
	if err := setup(&library, cli.LibraryDir); err != nil {
		fmt.Fprintf(os.Stderr, "First-time setup failed: %v\n", err)
		os.Exit(1)
	}

	ctx.Bind(&library)
	if err := ctx.Run(); err != nil {
		ctx.FatalIfErrorf(err)
	}
}
