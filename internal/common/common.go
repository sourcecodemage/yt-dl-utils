package common

import (
	"fmt"
	"hash/fnv"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// Regular expressions regexp
// Pattern is for an uncompiled naming pattern
// RE indicates a compiled regular expression.
var ChannelInfoJsonFileRegex = regexp.MustCompile(`^.+\s\[UC[A-Za-z0-9_-]{22}\]\.info\.json$`)
var ChannelNfoFileRegex = regexp.MustCompile(`^tvshow\.nfo$`)
var ChannelThumbnailFileRegex = regexp.MustCompile(`^.+\s\[UC[A-Za-z0-9_-]{22}\]\.jpg$`)
var ChannelPosterFileRegex = regexp.MustCompile(`^.+\s\[UC[A-Za-z0-9_-]{22}\]\.jpg$`)
var channelIdRegex = regexp.MustCompile(`\[(?P<id>UC[A-Za-z0-9_-]{22})\]`)
var ChannelDirectoryRegex = regexp.MustCompile(`^.+\s\[UC[A-Za-z0-9_-]{22}\]$`)

var VideoInfoJsonFileRegex = regexp.MustCompile(`^.+\s\[[A-Za-z0-9_-]{11}\]\.info\.json$`)
var VideoFileRegex = regexp.MustCompile(`^.+\s\[[A-Za-z0-9_-]{11}\]\.mkv$`)
var VideoNfoFileRegex = regexp.MustCompile(`^.+\s\[[A-Za-z0-9_-]{11}\]\.nfo$`)
var VideoThumbnailFileRegex = regexp.MustCompile(`^.+\s\[[A-Za-z0-9_-]{11}\]\.jpg$`)
var videoIdRegex = regexp.MustCompile(`\[(?P<id>[A-Za-z0-9_-]{11})\]`)

// More constants
var VideoInfoJsonFileExtension = ".info.json"
var VideoFileExtension = ".mkv"
var VideoNfoFileExtension = ".nfo"
var VideoThumbnailFileExtension = ".jpg"

type VideoRecord struct {
	Id      string
	Service string
	Reason  string
}

func ExtractChannelID(file string) string {
	matches := channelIdRegex.FindStringSubmatch(file)
	if len(matches) == 0 {
		return ""
	} else {
		return matches[channelIdRegex.SubexpIndex("id")]
	}
}

func ExtractVideoID(file string) string {
	matches := videoIdRegex.FindStringSubmatch(file)
	if len(matches) == 0 {
		return ""
	} else {
		return matches[videoIdRegex.SubexpIndex("id")]
	}
}

// copyFile copies file from the source path to the destination path and returns error.
func CopyFile(src_file_path, dst_file_path string) error {
	// Open the source file
	sourceFile, err := os.Open(src_file_path)
	if err != nil {
		return fmt.Errorf("failed to open source file: %w", err)
	}
	defer sourceFile.Close()

	// Create the destination file
	destFile, err := os.Create(dst_file_path)
	if err != nil {
		return fmt.Errorf("failed to create destination file: %w", err)
	}
	defer destFile.Close()

	// Efficiently stream the bytes from source to destination
	if _, err := io.Copy(destFile, sourceFile); err != nil {
		return fmt.Errorf("failed to copy data: %w", err)
	}

	// Flush the file system's in-memory buffers to stable storage
	if err := destFile.Sync(); err != nil {
		return fmt.Errorf("failed to sync destination file: %w", err)
	}
	return nil
}

var timestampPattern = regexp.MustCompile(`[0-9]+(?::[0-9]+)+`)

func SanitizeFilename(s string, restricted bool, isID *bool) string {
	if s == "" {
		return ""
	}

	// A nil isID represents Python's NO_DEFAULT sentinel.
	if restricted && (isID == nil || !*isID) {
		s = norm.NFKC.String(s)
	}

	s = timestampPattern.ReplaceAllStringFunc(s, func(match string) string {
		return strings.ReplaceAll(match, ":", "_")
	})

	var result strings.Builder
	for _, r := range s {
		switch {
		case restricted:
			if replacement, ok := accentReplacement(r); ok {
				result.WriteString(replacement)
				continue
			}
		case r == '\n':
			result.WriteRune('\x00')
			result.WriteRune(' ')
			continue
		}

		if isID == nil && !restricted && strings.ContainsRune(`"*:<>?|/\`, r) {
			switch r {
			case '/':
				result.WriteRune('\u29F8')
			case '\\':
				result.WriteRune('\u29F9')
			default:
				result.WriteRune(r + 0xFEE0)
			}
			continue
		}

		switch {
		case r == '?' || r < 32 || r == 127:
			continue
		case r == '"':
			if !restricted {
				result.WriteRune('\'')
			}
		case r == ':':
			result.WriteRune('\x00')
			if restricted {
				result.WriteRune('_')
			} else {
				result.WriteRune(' ')
			}
			result.WriteRune('\x00')
			result.WriteRune('-')
		case strings.ContainsRune(`\/|*<>`, r):
			result.WriteRune('\x00')
			result.WriteRune('_')
		case restricted && strings.ContainsRune("!&'()[]{}$;`^,#", r):
			result.WriteRune('\x00')
			result.WriteRune('_')
		case restricted && unicode.IsSpace(r):
			result.WriteRune('\x00')
			result.WriteRune('_')
		case restricted && r > 127:
			if !unicode.Is(unicode.Mn, r) &&
				!unicode.Is(unicode.Mc, r) &&
				!unicode.Is(unicode.Me, r) {
				result.WriteRune('\x00')
				result.WriteRune('_')
			}
		default:
			result.WriteRune(r)
		}
	}

	runes := collapseRepeatedMarkers([]rune(result.String()))
	if isID == nil {
		runes = trimMarkerEdges(runes)
	}

	output := strings.ReplaceAll(string(runes), "\x00", "")
	if output == "" {
		output = "_"
	}

	if isID != nil && !*isID {
		for strings.Contains(output, "__") {
			output = strings.ReplaceAll(output, "__", "_")
		}
		output = strings.Trim(output, "_")

		if restricted && strings.HasPrefix(output, "-_") {
			output = output[2:]
		}
		if strings.HasPrefix(output, "-") {
			output = "_" + output[1:]
		}
		output = strings.TrimLeft(output, ".")
		if output == "" {
			output = "_"
		}
	}

	return output
}

func accentReplacement(r rune) (string, bool) {
	switch r {
	case 'Â', 'Ã', 'Ä', 'À', 'Á', 'Å':
		return "A", true
	case 'Æ':
		return "AE", true
	case 'Ç':
		return "C", true
	case 'È', 'É', 'Ê', 'Ë':
		return "E", true
	case 'Ì', 'Í', 'Î', 'Ï':
		return "I", true
	case 'Ð':
		return "D", true
	case 'Ñ':
		return "N", true
	case 'Ò', 'Ó', 'Ô', 'Õ', 'Ö', 'Ő', 'Ø':
		return "O", true
	case 'Œ':
		return "OE", true
	case 'Ù', 'Ú', 'Û', 'Ü', 'Ű':
		return "U", true
	case 'Ý':
		return "Y", true
	case 'Þ':
		return "TH", true
	case 'ß':
		return "ss", true
	case 'à', 'á', 'â', 'ã', 'ä', 'å':
		return "a", true
	case 'æ':
		return "ae", true
	case 'ç':
		return "c", true
	case 'è', 'é', 'ê', 'ë':
		return "e", true
	case 'ì', 'í', 'î', 'ï':
		return "i", true
	case 'ð':
		return "o", true
	case 'ñ':
		return "n", true
	case 'ò', 'ó', 'ô', 'õ', 'ö', 'ő', 'ø':
		return "o", true
	case 'œ':
		return "oe", true
	case 'ù', 'ú', 'û', 'ü', 'ű':
		return "u", true
	case 'ý', 'ÿ':
		return "y", true
	case 'þ':
		return "th", true
	default:
		return "", false
	}
}

func collapseRepeatedMarkers(runes []rune) []rune {
	out := make([]rune, 0, len(runes))
	for i := 0; i < len(runes); {
		if runes[i] == '\x00' && i+1 < len(runes) {
			marker := runes[i+1]
			out = append(out, '\x00', marker)
			i += 2
			for i+1 < len(runes) && runes[i] == '\x00' && runes[i+1] == marker {
				i += 2
			}
			continue
		}
		out = append(out, runes[i])
		i++
	}
	return out
}

func trimMarkerEdges(runes []rune) []rune {
	start := 0
	if len(runes) >= 2 && runes[0] == '\x00' {
		start = 2
		for start < len(runes) {
			if runes[start] == '\x00' && start+1 < len(runes) {
				start += 2
			} else if isMarkerPadding(runes[start]) {
				start++
			} else {
				break
			}
		}
	}

	end := len(runes)
	if end-start >= 2 && runes[end-2] == '\x00' {
		end -= 2
		for end > start {
			if end-start >= 2 && runes[end-2] == '\x00' {
				end -= 2
			} else if isMarkerPadding(runes[end-1]) {
				end--
			} else {
				break
			}
		}
	}

	return runes[start:end]
}

func isMarkerPadding(r rune) bool {
	return r == ' ' || r == '_' || r == '-'
}

// findFiles performs resursive search from root_dir_path down for files matching regular expression.
// Hidden directories and files are skipped
// Returns a string slice of complete file paths
func FindFiles(root_dir_path string, regex *regexp.Regexp) ([]string, error) {
	var matches []string

	err := filepath.WalkDir(root_dir_path, func(path string, d fs.DirEntry, err error) error {
		// Check for hidden files and directories (starting with a dot)
		// Check if it's a file and matches the target regular expression pattern. Excludes apple nfo metadata files starting with "._" and other hidden files.
		if strings.HasPrefix(d.Name(), ".") {
			if d.IsDir() {
				slog.Info(fmt.Sprintf("Skipping hidden directory %s.", d.Name()))
				return filepath.SkipDir // Skip the entire directory
			}

			slog.Info(fmt.Sprintf("Skipping hidden file at path %s.", d.Name()))
			return nil // Skip the hidden file
		}

		if !d.IsDir() {
			if regex.MatchString(path) {
				matches = append(matches, path)
				slog.Info(fmt.Sprintf("Added matching file %s to the findfiles list.", path))
			} else {
				slog.Info(fmt.Sprintf("Not adding non-matching files to the findfiles list. File at path %s does not match the regex. Skipping.", path))
			}
		} else {
			slog.Info(fmt.Sprintf("Not adding directory %s to the findfiles list. Skipping...", d.Name()))
		}
		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("Error walking the path: %w\n", err)
	}

	return matches, nil
}

// FindDirectories appends absolute paths of directories whose names match regex.
// Depth is inclusive, with the root at depth zero. Symlinks are not followed.
// Matches found before an error remain in directories.
func FindDirectories(rootDirPath string, minDepth, maxDepth int, regex *regexp.Regexp, directories *[]string) error {
	if minDepth < 0 || maxDepth < minDepth {
		return fmt.Errorf("invalid directory depth range: %d to %d", minDepth, maxDepth)
	}
	if regex == nil {
		return fmt.Errorf("directory name regular expression is nil")
	}
	if directories == nil {
		return fmt.Errorf("directory results slice is nil")
	}

	root, err := filepath.Abs(rootDirPath)
	if err != nil {
		return fmt.Errorf("resolve root directory: %w", err)
	}

	err = filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if !entry.IsDir() {
			if path == root {
				return fmt.Errorf("root path %q is not a directory", root)
			}
			return nil
		}

		relativePath, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		depth := 0
		if relativePath != "." {
			depth = strings.Count(relativePath, string(filepath.Separator)) + 1
		}
		if depth >= minDepth && regex.MatchString(entry.Name()) {
			*directories = append(*directories, path)
		}
		if depth == maxDepth {
			return filepath.SkipDir
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("walk directory %q: %w", root, err)
	}
	return nil
}

// createEpisodeId create hash of video id , truncates it to 5 digits, and returns it and an error.
func CreateEpisodeId(id string) (int, error) {
	h := fnv.New32a()
	h.Write([]byte(id))
	// Map the 32-bit hash into the range [10000, 99999]
	return int(h.Sum32()%90000) + 10000, nil

}

func CreateEpisodeTimes(upload_date, videoId string) (time.Time, string, string, string, error) {
	loc, _ := time.LoadLocation("America/Denver")
	uploadTime, err := time.ParseInLocation("20060102", upload_date, loc)
	if err != nil {
		return time.Time{}, "", "", "", fmt.Errorf("Error parsing date: %v", err)
	}
	year, month, day := uploadTime.Date()
	season_string := fmt.Sprintf("%d", int(year)) // Use the year as the season string
	episode_id, err := CreateEpisodeId(videoId)
	if err != nil {
		return time.Time{}, "", "", "", fmt.Errorf("Error generating episode id: %v", err)
	}
	episode_string := fmt.Sprintf("%02d%02d%05d", int(month), int(day), episode_id) // Use the MMDDHHMMSS as the episode string
	aired_string := uploadTime.Format("2006-01-02")                                 // Format the aired date as YYYY-MM-DD

	return uploadTime, season_string, episode_string, aired_string, nil
}
