package logger

import (
	"log/slog"
	"os"
)

type LoggerApi struct {
	Logger *slog.Logger
}

func NewLogger() *LoggerApi {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	return &LoggerApi{Logger: logger}
}
