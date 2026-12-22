package logger

import (
	"io"
	"log/slog"
	"os"
)

var logger *slog.Logger

func init() {
	SetOutput(os.Stdout)
}

// SetOutput sends log lines to w. Tests use it to check what gets logged.
func SetOutput(w io.Writer) {
	opts := &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}
	logger = slog.New(slog.NewTextHandler(w, opts))
}

func Info(msg string, args ...any) {
	logger.Info(msg, args...)
}

func Warn(msg string, args ...any) {
	logger.Warn(msg, args...)
}

func Debug(msg string, args ...any) {
	logger.Debug(msg, args...)
}

func Error(msg string, args ...any) {
	logger.Error(msg, args...)
}
