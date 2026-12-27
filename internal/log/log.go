package log

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"sync"
)

// MultiHandler fans out log records to multiple slog.Handlers.
type MultiHandler struct {
	mu       sync.RWMutex
	handlers []slog.Handler
}

func NewMultiHandler(handlers ...slog.Handler) *MultiHandler {
	return &MultiHandler{handlers: append([]slog.Handler(nil), handlers...)}
}

func (m *MultiHandler) currentHandlers() []slog.Handler {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.handlers
}

func (m *MultiHandler) addHandler(handler slog.Handler) {
	m.mu.Lock()
	defer m.mu.Unlock()
	handlers := make([]slog.Handler, len(m.handlers)+1)
	copy(handlers, m.handlers)
	handlers[len(m.handlers)] = handler
	m.handlers = handlers
}

func (m *MultiHandler) Enabled(ctx context.Context, level slog.Level) bool {
	for _, h := range m.currentHandlers() {
		if h.Enabled(ctx, level) {
			return true
		}
	}
	return false
}

func (m *MultiHandler) Handle(ctx context.Context, r slog.Record) error {
	for _, h := range m.currentHandlers() {
		if h.Enabled(ctx, r.Level) {
			if err := h.Handle(ctx, r.Clone()); err != nil {
				return err
			}
		}
	}
	return nil
}

func (m *MultiHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	handlers := m.currentHandlers()
	next := make([]slog.Handler, len(handlers))
	for i, h := range handlers {
		next[i] = h.WithAttrs(attrs)
	}
	return NewMultiHandler(next...)
}

func (m *MultiHandler) WithGroup(name string) slog.Handler {
	handlers := m.currentHandlers()
	next := make([]slog.Handler, len(handlers))
	for i, h := range handlers {
		next[i] = h.WithGroup(name)
	}
	return NewMultiHandler(next...)
}

func Init(consoleLogLevel string) error {

	// Configure console logging
	var consoleLoglevel slog.Level
	if err := consoleLoglevel.UnmarshalText([]byte(consoleLogLevel)); err != nil {
		return err
	}

	// Console: human-readable text, INFO and above
	consoleHandler := slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level:     consoleLoglevel,
		AddSource: true,
	})

	logger := slog.New(NewMultiHandler(consoleHandler))
	slog.SetDefault(logger)
	return nil

}

func AddFileHandler(logger *slog.Logger, fileLogLevel string, logFilePath string) (*os.File, error) {
	if logger == nil {
		return nil, fmt.Errorf("add file handler: logger is nil")
	}
	handler, ok := logger.Handler().(*MultiHandler)
	if !ok || handler == nil {
		return nil, fmt.Errorf("add file handler: logger does not use a MultiHandler")
	}

	var fileLoglevel slog.Level
	if err := fileLoglevel.UnmarshalText([]byte(fileLogLevel)); err != nil {
		return nil, fmt.Errorf("parse file log level: %w", err)
	}
	logFile, err := os.OpenFile(logFilePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND|os.O_TRUNC, 0644)
	if err != nil {
		return nil, fmt.Errorf("open log file %q: %w", logFilePath, err)
	}
	fileHandler := slog.NewTextHandler(logFile, &slog.HandlerOptions{
		Level:     fileLoglevel,
		AddSource: true,
	})

	handler.addHandler(fileHandler)
	return logFile, nil
}
