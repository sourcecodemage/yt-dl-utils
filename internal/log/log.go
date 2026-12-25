package log

import (
	"context"
	"log/slog"
	"os"
)

// MultiHandler fans out log records to multiple slog.Handlers.
type MultiHandler struct {
	handlers []slog.Handler
}

func NewMultiHandler(handlers ...slog.Handler) *MultiHandler {
	return &MultiHandler{handlers: handlers}
}

func (m *MultiHandler) Enabled(ctx context.Context, level slog.Level) bool {
	for _, h := range m.handlers {
		if h.Enabled(ctx, level) {
			return true
		}
	}
	return false
}

func (m *MultiHandler) Handle(ctx context.Context, r slog.Record) error {
	for _, h := range m.handlers {
		if h.Enabled(ctx, r.Level) {
			if err := h.Handle(ctx, r.Clone()); err != nil {
				return err
			}
		}
	}
	return nil
}

func (m *MultiHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	next := make([]slog.Handler, len(m.handlers))
	for i, h := range m.handlers {
		next[i] = h.WithAttrs(attrs)
	}
	return NewMultiHandler(next...)
}

func (m *MultiHandler) WithGroup(name string) slog.Handler {
	next := make([]slog.Handler, len(m.handlers))
	for i, h := range m.handlers {
		next[i] = h.WithGroup(name)
	}
	return NewMultiHandler(next...)
}

func Init(consolLogLevel, fileLogLevel string, logFilePath string) (*os.File, error) {

	// Configure console logging
	var consoleLoglevel slog.Level
	if err := consoleLoglevel.UnmarshalText([]byte(consolLogLevel)); err != nil {
		return nil, err
	}

	// Console: human-readable text, INFO and above
	consoleHandler := slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level:     consoleLoglevel,
		AddSource: true,
	})

	// Configure file logging
	// open log file for writing, truncate if exists
	logFile, err := os.OpenFile(logFilePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND|os.O_TRUNC, 0644)
	if err != nil {
		panic(err)
	}
	// Parse file log level
	var fileLoglevel slog.Level
	if err := fileLoglevel.UnmarshalText([]byte(fileLogLevel)); err != nil {
		return logFile, err
	}
	// File: structured JSON, DEBUG and above
	// fileHandler := slog.NewJSONHandler(logFile, &slog.HandlerOptions{
	// 	Level:     slog.LevelDebug,
	// 	AddSource: true,
	// })
	fileHandler := slog.NewTextHandler(logFile, &slog.HandlerOptions{
		Level:     fileLoglevel,
		AddSource: true,
	})

	logger := slog.New(NewMultiHandler(consoleHandler, fileHandler))
	slog.SetDefault(logger)
	return logFile, nil

}
