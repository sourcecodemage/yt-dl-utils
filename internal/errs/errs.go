package errs

import (
	"fmt"
	"log/slog"
	"path/filepath"
	"runtime"
)

type SourceError struct {
	Err   error
	File  string
	Line  int
	Attrs []slog.Attr
}

func (e *SourceError) Error() string {
	return e.Err.Error()
}

func (e *SourceError) Unwrap() error {
	return e.Err
}

func Errorf(format string, args ...any) error {
	_, file, line, ok := runtime.Caller(1)
	err := fmt.Errorf(format, args...)
	if !ok {
		return err
	}
	return fmt.Errorf("%s:%d: %w", filepath.Base(file), line, err)
}

// Wrap attaches the caller's file and line number if not already present.
func Wrap(err error, attrs ...slog.Attr) error {
	if err == nil {
		return nil
	}
	// Skip 1 frame to get the caller of Wrap
	_, file, line, ok := runtime.Caller(1)
	if !ok {
		return err
	}
	return &SourceError{
		Err:   err,
		File:  file,
		Line:  line,
		Attrs: attrs,
	}
}
