package main

import (
	"os"

	"github.com/alecthomas/kong"
	"github.com/sourcecodemage/yt-dl-utils/internal/app"
	"github.com/sourcecodemage/yt-dl-utils/internal/cmd"
	"github.com/sourcecodemage/yt-dl-utils/internal/config"
	"github.com/sourcecodemage/yt-dl-utils/internal/errs"
	"github.com/sourcecodemage/yt-dl-utils/internal/log"
)

// main function orchestrates the command-line interface and dispatches commands to their respective handlers.
func main() {

	appConfig := config.NewAppConfig()
	if err := log.Init(appConfig.ConsoleLogLevel); err != nil {
		errs.LogFatalError(err)
		os.Exit(1)
	}

	cli := cmd.CLI{}
	parser, err := kong.New(&cli,
		kong.Name("yt-dl-utils"),
		kong.Description("A CLI wrapper to provide extra functionality to yt-dlp."),
		kong.UsageOnError(),
		kong.Bind(&appConfig),
	)
	if err != nil {
		errs.LogFatalError(err)
		os.Exit(1)
	}

	ctx, err := parser.Parse(os.Args[1:])
	if err != nil {
		errs.LogFatalError(err)
		os.Exit(1)
	}
	appConfig.AppHomeDir = cli.AppHomeDir
	myApp := app.NewApp(appConfig, ctx)

	if err := myApp.Initialize(); err != nil {
		errs.LogFatalError(err)
		os.Exit(1)
	}

	if err := myApp.Run(); err != nil {
		errs.LogFatalError(err)
		os.Exit(1)
	}

}
