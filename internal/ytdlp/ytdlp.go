package ytdlp

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/sourcecodemage/yt-dl-utils/internal/errs"
	"github.com/sourcecodemage/yt-dl-utils/internal/library"
)

type Ytdlp struct {
	// Add fields for Ytdlp configuration if needed
	BatchFile           string
	ChannelBatchFile    string
	CookieFile          string
	DownloadArchiveFile string
	DownloadsDir        string
	FfmpegFile          string
	TempDir             string
	updatedFile         string
	YtdlpFile           string
}

func validateExecutable(path, name string) error {
	if filepath.Base(path) == path && filepath.VolumeName(path) == "" && path != "." && path != ".." {
		if _, err := exec.LookPath(path); err != nil {
			return fmt.Errorf("resolve %s executable: %w", name, err)
		}
		return nil
	}

	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("verify %s file exists: %w", name, err)
	}
	if info.IsDir() {
		return fmt.Errorf("verify %s file exists: path is a directory", name)
	}
	return nil
}

func NewYtdlp(ytdlpFile, ffmpegFile, updatedFile, appHomeDir, downloadsDir, tempDir string) (*Ytdlp, error) {
	y := &Ytdlp{}
	y.BatchFile = filepath.Join(tempDir, "youtube_batch.txt")
	y.ChannelBatchFile = filepath.Join(tempDir, "youtube_channel_batch.txt")
	y.CookieFile = filepath.Join(appHomeDir, "cookies.txt")
	if _, err := os.Stat(y.CookieFile); os.IsNotExist(err) {
		return nil, fmt.Errorf("Verify cookie file: %w", errs.Wrap(err, slog.String("CookieFile", y.CookieFile)))
	}
	y.DownloadArchiveFile = filepath.Join(tempDir, "youtube_download_archive.txt")
	y.DownloadsDir = downloadsDir
	y.FfmpegFile = ffmpegFile
	if err := validateExecutable(y.FfmpegFile, "ffmpeg"); err != nil {
		return nil, errs.Wrap(err, slog.String("FfmpegFile", y.FfmpegFile))
	}

	y.TempDir = tempDir
	if _, err := os.Stat(y.TempDir); os.IsNotExist(err) {
		return nil, fmt.Errorf("Verify temp dir exists: %w", errs.Wrap(err, slog.String("TempDir", y.TempDir)))
	}
	y.YtdlpFile = ytdlpFile
	if err := validateExecutable(y.YtdlpFile, "yt-dlp"); err != nil {
		return nil, errs.Wrap(err, slog.String("YtdlpFile", y.YtdlpFile))
	}
	y.updatedFile = updatedFile

	return y, nil
}

func (y *Ytdlp) Update() error {
	if y.updatedFile == "" {
		return fmt.Errorf("Update ytdlp: updated file path is not set")
	}

	_, err := os.Stat(y.updatedFile)
	if err != nil {
		if !os.IsNotExist(err) {
			return fmt.Errorf("Checking if updatedFile exists: %w", errs.Wrap(err, slog.String("UpdatedFile", y.updatedFile)))
		}
	} else {
		// read in  the	existing file
		content, err := os.ReadFile(y.updatedFile)
		if err != nil {
			return fmt.Errorf("Read updated file: %w", errs.Wrap(err, slog.String("UpdatedFile", y.updatedFile)))
		}
		today := time.Now().Format("2006-01-02")
		if strings.TrimSpace(string(content)) == today {
			return nil
		}

	}

	cmd := exec.Command(y.YtdlpFile, "--update-to", "nightly")
	cmd.Dir = y.TempDir
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("Update ytdlp: %w", errs.Wrap(err))
	}
	if err := os.WriteFile(y.updatedFile, []byte(time.Now().Format("2006-01-02")+"\n"), 0644); err != nil {
		return fmt.Errorf("Update ytdlp: write updated file: %w", errs.Wrap(err, slog.String("UpdatedFile", y.updatedFile)))
	}

	updatedFileFd, err := os.Create(y.updatedFile)
	if err != nil {
		return fmt.Errorf("Create updated file: %w", errs.Wrap(err, slog.String("UpdatedFile", y.updatedFile)))
	}
	defer updatedFileFd.Close()
	if _, err := updatedFileFd.WriteString(string([]byte(time.Now().Format("2006-01-02") + "\n"))); err != nil {
		return fmt.Errorf("Write updated file: %w", errs.Wrap(err, slog.String("UpdatedFile", y.updatedFile)))
	}

	return nil

}

// CheckYouTubeCookies probes the signed-in subscriptions feed without downloading videos.
func (y *Ytdlp) CheckYouTubeCookies() error {
	info, err := os.Stat(y.CookieFile)
	if err != nil {
		return fmt.Errorf("check YouTube cookie file: %w", err)
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("YouTube cookie file %q is not a regular file", y.CookieFile)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, y.YtdlpFile,
		"--ignore-config",
		"--cookies", y.CookieFile,
		"--no-cache-dir",
		"--flat-playlist",
		"--playlist-end", "1",
		"--dump-single-json",
		":ytsubs",
	)
	cmd.Dir = y.TempDir
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return fmt.Errorf("YouTube cookie authentication check: %w", ctx.Err())
		}
		if detail := strings.TrimSpace(stderr.String()); detail != "" {
			return fmt.Errorf("YouTube cookie authentication check failed: %w: %s", err, detail)
		}
		return fmt.Errorf("YouTube cookie authentication check failed: %w", err)
	}

	var result struct {
		Type string `json:"_type"`
		ID   string `json:"id"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &result); err != nil {
		return fmt.Errorf("decode YouTube authentication check response: %w", err)
	}
	if result.Type != "playlist" || result.ID != "subscriptions" {
		return fmt.Errorf("YouTube cookie authentication check returned an unexpected subscriptions response")
	}
	slog.Info("YouTube cookie authentication check passed")
	return nil
}

func (y *Ytdlp) DownloadVideos(l *library.Library) error {
	if err := y.CheckYouTubeCookies(); err != nil {
		return fmt.Errorf("DownloadVideos: %w", err)
	}

	cmd := exec.Command(y.YtdlpFile,
		"--batch-file", y.BatchFile,
		"--cookies", y.CookieFile,
		"--download-archive", y.DownloadArchiveFile,
		"--write-subs",
		"--sub-langs", "en",
		"--embed-chapters",
		"--embed-metadata",
		"--embed-subs",
		"--compat-options", "allow-unsafe-exec-expansion",
		"--ffmpeg-location", y.FfmpegFile,
		"--force-overwrites",
		"--ignore-no-formats-error",
		"--ignore-errors",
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
		"--paths", "temp:"+y.DownloadsDir,
		"--remux-video", "mkv",
		"-t", "mkv",
		"-t", "sleep",
		"--verbose",
		"--write-info-json",
		"--embed-thumbnail",
		"--write-thumbnail",
		"--convert-thumbnails", "jpg",
	)

	cmd.Dir = y.TempDir
	var stdoutBuf, stderrBuf bytes.Buffer

	// Write to both the terminal and the buffer simultaneously
	cmd.Stdout = io.MultiWriter(os.Stdout, &stdoutBuf)
	cmd.Stderr = io.MultiWriter(os.Stderr, &stderrBuf)

	cmd.Run()

	fmt.Println("\n--- Captured Results ---")
	fmt.Printf("Stdout: %s", stdoutBuf.String())
	fmt.Printf("Stderr: %s", stderrBuf.String())

	// if err != nil {
	// 	return fmt.Errorf("DownloadVideos: %w", errs.Wrap(err))
	// }

	return nil
}

func (y *Ytdlp) DownloadChannelMetadata(l *library.Library) error {
	cmd := exec.Command(y.YtdlpFile,
		"--batch-file", y.ChannelBatchFile,
		"--compat-options", "allow-unsafe-exec-expansion",
		"--convert-thumbnails", "jpg",
		"--cookies", y.CookieFile,
		"--js-runtimes", "deno:/opt/homebrew/bin/deno",
		"--js-runtimes", "node:/opt/homebrew/bin/node",
		"--js-runtimes", "quickjs:/opt/homebrew/bin/qjs",
		"--no-abort-on-error",
		"--output", "%(channel)s [%(channel_id)s]/%(title)s [%(channel_id)s].%(ext)s",
		"--paths", "home:"+l.LibraryPath,
		"--paths", "temp:"+y.DownloadsDir,
		"--playlist-items", "0,0",
		"--verbose",
		"--write-info-json",
		"--write-thumbnail",
		"-t", "sleep",
	)

	cmd.Dir = y.TempDir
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
