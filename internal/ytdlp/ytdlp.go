package ytdlp

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/sourcecodemage/yt-dl-utils/internal/errs"
	"github.com/sourcecodemage/yt-dl-utils/internal/library"
)

type Ytdlp struct {
	// Add fields for Ytdlp configuration if needed
	YtdlpBatchFile           string
	YtdlpCookieFile          string
	YtdlpDownloadArchiveFile string
	YtdlpFfmpegFile          string
	YtdlpFile                string
	YtdlpTempDir             string
	YtdlpWorkDir             string
	YtdlpChannelBatchFile    string
}

func (y *Ytdlp) New(ytdlpFile string, ytdlpWorkDir string, ffmpegFile string) error {
	y.YtdlpWorkDir = ytdlpWorkDir
	y.YtdlpDownloadArchiveFile = filepath.Join(y.YtdlpWorkDir, "youtube_download_archive.txt")
	y.YtdlpBatchFile = filepath.Join(y.YtdlpWorkDir, "youtube_batch.txt")
	y.YtdlpChannelBatchFile = filepath.Join(y.YtdlpWorkDir, "youtube_channel_batch.txt")
	y.YtdlpTempDir = filepath.Join(y.YtdlpWorkDir, "downloads")
	if err := os.MkdirAll(y.YtdlpTempDir, 0755); err != nil {
		return fmt.Errorf("failed to create temp dir: %w", errs.Wrap(err))
	}
	y.YtdlpFile = ytdlpFile
	if _, err := os.Stat(y.YtdlpFile); os.IsNotExist(err) {
		return fmt.Errorf("Verify yt-dlp file: YtdlpFile %s: %w", y.YtdlpFile, errs.Wrap(err))
	}

	y.YtdlpCookieFile = filepath.Join(y.YtdlpWorkDir, "cookies.txt")
	if _, err := os.Stat(y.YtdlpCookieFile); os.IsNotExist(err) {
		return fmt.Errorf("Verify cookie file: YtdlpCookieFile %s: %w", y.YtdlpCookieFile, errs.Wrap(err))
	}
	y.YtdlpFfmpegFile = ffmpegFile
	if _, err := os.Stat(y.YtdlpFfmpegFile); os.IsNotExist(err) {
		return fmt.Errorf("Verify ffmpeg file: YtdlpFfmpegFile %s: %w", y.YtdlpFfmpegFile, errs.Wrap(err))
	}

	return nil
}

func (y *Ytdlp) Update() error {

	cmd := exec.Command(y.YtdlpFile, "--update-to", "nightly")
	cmd.Dir = y.YtdlpWorkDir
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("Update ytdlp: %w", errs.Wrap(err))
	}
	return nil

}

func (y *Ytdlp) DownloadVideos(l *library.Library) error {
	cmd := exec.Command(y.YtdlpFile,
		"--batch-file", y.YtdlpBatchFile,
		"--cookies", y.YtdlpCookieFile,
		"--download-archive", y.YtdlpDownloadArchiveFile,
		"--write-subs",
		"--sub-langs", "en",
		"--embed-chapters",
		"--embed-metadata",
		"--embed-subs",
		"--compat-options", "allow-unsafe-exec-expansion",
		"--ffmpeg-location", y.YtdlpFfmpegFile,
		"--force-overwrites",
		"--ignore-no-formats-error",
		"--js-runtimes", "deno:/opt/homebrew/bin/deno",
		"--js-runtimes", "node:/opt/homebrew/bin/node",
		"--js-runtimes", "quickjs:/opt/homebrew/bin/qjs",
		"--mark-watched",
		"--match-filters", "is_live!=true",
		"--match-filters", "was_live!=true",
		"--match-filters", "live_status!=is_upcoming",
		"--match-filters", "availability!=subscriber_only",
		"--match-filters", "availability!=private",
		"--match-filters", "original_url!*=/shorts/ & url!*=/shorts/",
		"--no-abort-on-error",
		"--no-playlist",
		"--no-progress",
		"--no-quiet",
		"--no-warnings",
		"--no-write-playlist-metafiles",
		"--output", "%(channel)s [%(channel_id)s]/Season %(upload_date>%Y)s/%(channel)s - S%(upload_date>%Y)sE%(upload_date>%m%d)s - %(title)s [%(id)s].%(ext)s",
		"--paths", "home:"+l.LibraryPath,
		"--paths", "temp:"+y.YtdlpTempDir,
		"--remux-video", "mkv",
		"-t", "mkv",
		"-t", "sleep",
		"--verbose",
		"--write-info-json",
		"--embed-thumbnail",
		"--write-thumbnail",
		"--convert-thumbnails", "jpg",
	)

	cmd.Dir = y.YtdlpWorkDir
	var stdoutBuf, stderrBuf bytes.Buffer

	// Write to both the terminal and the buffer simultaneously
	cmd.Stdout = io.MultiWriter(os.Stdout, &stdoutBuf)
	cmd.Stderr = io.MultiWriter(os.Stderr, &stderrBuf)

	err := cmd.Run()

	fmt.Println("\n--- Captured Results ---")
	fmt.Printf("Stdout: %s", stdoutBuf.String())
	fmt.Printf("Stderr: %s", stderrBuf.String())

	if err != nil {
		return fmt.Errorf("DownloadVideos: %w", errs.Wrap(err))
	}

	return nil
}

// TODO download channel metadata
func (y *Ytdlp) DownloadChannelMetadata(l *library.Library) error {
	cmd := exec.Command(y.YtdlpFile,
		"--batch-file", y.YtdlpChannelBatchFile,
		"--compat-options", "allow-unsafe-exec-expansion",
		"--convert-thumbnails", "jpg",
		"--cookies", y.YtdlpCookieFile,
		"--js-runtimes", "deno:/opt/homebrew/bin/deno",
		"--js-runtimes", "node:/opt/homebrew/bin/node",
		"--js-runtimes", "quickjs:/opt/homebrew/bin/qjs",
		"--no-abort-on-error",
		"--output", "%(channel)s [%(channel_id)s]/%(title)s [%(channel_id)s].%(ext)s",
		"--paths", "home:"+l.LibraryPath,
		"--paths", "temp:"+y.YtdlpTempDir,
		"--playlist-items", "0,0",
		"--verbose",
		"--write-info-json",
		"--write-thumbnail",
		"-t", "sleep",
	)

	cmd.Dir = y.YtdlpWorkDir
	var stdoutBuf, stderrBuf bytes.Buffer

	// Write to both the terminal and the buffer simultaneously
	cmd.Stdout = io.MultiWriter(os.Stdout, &stdoutBuf)
	cmd.Stderr = io.MultiWriter(os.Stderr, &stderrBuf)

	err := cmd.Run()

	fmt.Println("\n--- Captured Results ---")
	fmt.Printf("Stdout: %s", stdoutBuf.String())
	fmt.Printf("Stderr: %s", stderrBuf.String())

	if err != nil {
		return fmt.Errorf("DownloadVideos: %w", errs.Wrap(err))
	}

	return nil
}
