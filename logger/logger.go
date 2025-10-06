package logger

import (
	"log/slog"
	"os"
)

type Logger interface {
	Debug(msg string, args ...any)
	Info(msg string, args ...any)
	Warn(msg string, args ...any)
	Error(msg string, args ...any)
	WithError(err error) Logger
	WithField(key string, value interface{}) Logger
}

type logger struct {
	*slog.Logger
}

func New(level string, format string) Logger {
	var logLevel slog.Level
	switch level {
	case "debug":
		logLevel = slog.LevelDebug
	case "info":
		logLevel = slog.LevelInfo
	case "warn":
		logLevel = slog.LevelWarn
	case "error":
		logLevel = slog.LevelError
	default:
		logLevel = slog.LevelInfo
	}

	opts := &slog.HandlerOptions{
		Level: logLevel,
	}

	var handler slog.Handler
	if format == "json" {
		handler = slog.NewJSONHandler(os.Stdout, opts)
	} else {
		handler = slog.NewTextHandler(os.Stdout, opts)
	}

	return &logger{
		Logger: slog.New(handler),
	}
}

func (l *logger) WithError(err error) Logger {
	return &logger{
		Logger: l.Logger.With("error", err.Error()),
	}
}

func (l *logger) WithField(key string, value interface{}) Logger {
	return &logger{
		Logger: l.Logger.With(key, value),
	}
}
