package cmd

import (
	"database/sql"
	"fmt"
	"path/filepath"

	"github.com/alecthomas/kong"
	_ "modernc.org/sqlite"
	"os"
)

type Globals struct {
	BatchFile              string          `help:"Path to file containing youtube video urls."`
	ChannelInventoryFile   string          `help:"Path to file containing list of youtube channel urls."`
	ChannelUnavailableFile string          `help:"Path to file containing list of unavailable youtube channel urls."`
	Config                 kong.ConfigFlag `short:"c" help:"Path to configuration file."`
	CookiesFile            string          `help:"Path to file containing netscape formatted cookies for youtube authorization."`
	CookiesFromBrowserDir  string          `help:"Path to Firefox user profile to source youtube authentication cookies from."`
	DownloadArchiveFile    string          `help:"Path to download archive file."`
	FfmpegFile             string          `help:"Path to ffmpeg binary for video and audio processing."`
	HomeDir                string          `help:"Path to the youtube library root directory."`
	VideoInventoryFile     string          `help:"Path to the youtube library inventory file."`
	ListDir                string          `help:"Path to the youtube lists folder."`
	LogDir                 string          `help:"Path to the youtube log directory."`
	TempDir                string          `help:"Path to the temporary directory for downloads."`
	VideoBlacklistFile     string          `help:"Path to file containing list of unwanted youtube video ids."`
	VideoUnavailableFile   string          `help:"Path to file containing list of unavailable youtube video ids."`
	YtdlpFile              string          `help:"Path to ffmpeg binary for video and audio processing."`
	Verbose                bool            `help:"Include debugging messages in output." default:"false"`
}

type CLI struct {
	Globals                 `embed:""`
	DBPath                  string                     `help:"Path to SQLite database." env:"MYCLI_DB_PATH"`
	db                      *sql.DB                    `kong:"-"`
	CreateNFO               CreateNFOCmd               `cmd:"" help:"Create NFO files for videos and shows from info.json data."`
	DownloadVideos          DownloadVideosCmd          `cmd:"" help:"Download youtube videos and their metadata to the DstDir"`
	DownloadVideoMetadata   DownloadVideoMetadataCmd   `cmd:"" help:"Downloads youtube video metadata."`
	DownloadChannelMetadata DownloadChannelMetadataCmd `cmd:"" help:"Downloads youtube channel metadata."`
	Version                 VersionCmd                 `cmd:"" help:"Print the version."`
	RenameVideoFiles        RenameVideoFilesCmd        `cmd:"" help:"Rename video files according to standard format and metadata in info.json file."`
}

// AfterApply opens the SQLite database and binds it for command Run methods.
func (c *CLI) AfterApply(ctx *kong.Context) error {

	dbPath := c.DBPath
	if dbPath == "" {
		exe, err := os.Executable()
		if err != nil {
			return fmt.Errorf("resolve config dir: %w", err)
		}
		dbPath = filepath.Join(filepath.Dir(exe), "config", "yt-dl-utils.db")
	}

	if err := os.MkdirAll(filepath.Dir(dbPath), 0755); err != nil {
		return fmt.Errorf("create db directory: %w", err)
	}

	dsn := fmt.Sprintf("%s?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(ON)", dbPath)
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return fmt.Errorf("open database %s: %w", dbPath, err)
	}

	if err := db.Ping(); err != nil {
		db.Close()
		return fmt.Errorf("connect to database %s: %w", dbPath, err)
	}

	// initialize the database table
	if err := initializeDb(db); err != nil {
		db.Close()
		return err
	}

	c.db = db
	// Bind *sql.DB so any command's Run() method can request it as an argument
	ctx.Bind(db)
	return nil

}

// AfterRun closes the database opened in AfterApply.
func (c *CLI) AfterRun(ctx *kong.Context) error {
	return c.db.Close()
}
