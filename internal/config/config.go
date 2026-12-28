package config

import (
	"encoding/json"
	"os"

	"github.com/sourcecodemage/yt-dl-utils/internal/library"
	"github.com/sourcecodemage/yt-dl-utils/internal/ytdlp"
)

type ConfigDefaults struct {
	ConsoleLogLevel string
	FfmpegFile      string
	FileLogLevel    string
	YtdlpFile       string
}

func DefaultConfigFile() ConfigDefaults {
	return ConfigDefaults{
		ConsoleLogLevel: "warn",
		FfmpegFile:      "ffmpeg",
		FileLogLevel:    "warn",
		YtdlpFile:       "yt-dlp",
	}
}

type Config struct {
	AppHomeDir      string          `validate:"required,dir"`
	BackupDir       string          `validate:"required,dir"`
	ConfigFilePath  string          `validate:"required"`
	ConsoleLogLevel string          `validate:"required" json:"console_log_level" help:"Console Logging level (e.g., debug, info, warn, error)." default:"info" `
	DownloadsDir    string          `validate:"required,dir"`
	FfmpegFile      string          `json:"ffmpeg_file" validate:"required"`
	FileLogLevel    string          `json:"file_log_level" validate:"required"`
	Library         library.Library `json:"-"`
	LibraryDir      string          `json:"library_dir" validate:"required,dir"`
	LogDir          string          `help:"Path to the youtube log directory."`
	LogFd           *os.File        `help:"File descriptor for the log file."`
	MarkerFile      string          `validate:"required,file" help:"Path to the marker file."`
	SeedDir         string          `validate:"required,dir" help:"Path to the seed data directory."`
	TempDir         string          `validate:"required,dir" help:"Path to the temporary directory for working files."`
	Ytdlp           ytdlp.Ytdlp     `kong:"-" help:"Configuration for yt-dlp." json:"-"`
	YtdlpFile       string          `json:"ytdlp_file" validate:"required"`
}

func NewAppConfig() *Config {
	return &Config{
		ConsoleLogLevel: "warn",
		FfmpegFile:      "ffmpeg",
		FileLogLevel:    "warn",
		YtdlpFile:       "yt-dlp",
	}

}

func (appConfig *Config) LoadAppConfig(config_file_path string) error {
	configFile, err := os.Open(config_file_path)
	if err != nil {
		return err
	}
	defer configFile.Close()
	if err := json.NewDecoder(configFile).Decode(appConfig); err != nil {
		return err
	}

	return nil
}
