package main

import (
	"errors"
	"fmt"
	"log/slog"

	"github.com/alecthomas/kong"
	"github.com/sourcecodemage/yt-dl-utils/internal/cmd"
	"github.com/sourcecodemage/yt-dl-utils/internal/errs"
)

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

	if err := ctx.Run(); err != nil {
		logFatalError(err)
		ctx.FatalIfErrorf(err)
	}
}

func logFatalError(err error) {
	var srcErr *errs.SourceError
	if errors.As(err, &srcErr) {
		args := []any{
			slog.String("origin", fmt.Sprintf("%s:%d", srcErr.File, srcErr.Line)),
		}
		// Build log arguments starting with the exact origin
		for _, attr := range srcErr.Attrs {
			args = append(args, attr)
		}
		slog.Error(srcErr.Error(), args...)

	} else {
		slog.Error(err.Error())
	}
}
