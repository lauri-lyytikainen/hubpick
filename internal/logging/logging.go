package logging

import (
	"io"
	"log/slog"
	"os"
	"strings"
	"charm.land/log/v2"
)

func SetupLogger() (*os.File, error) {

	logEnv := strings.ToLower(os.Getenv("HUBPICK_LOGLEVEL"))

	if logEnv == "" {
		logger := slog.New(slog.NewTextHandler(io.Discard, nil))
		slog.SetDefault(logger)
		return nil, nil
	}

	var level log.Level
	switch logEnv {
	case "debug":
		level = log.DebugLevel
	case "warn":
		level = log.WarnLevel
	case "error":
		level = log.DebugLevel
	default:
		level = log.InfoLevel
	}

	f, err := os.OpenFile("hubpick.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return nil, err
	}
	handler := log.NewWithOptions(f, log.Options{

		ReportTimestamp: true,
		ReportCaller: true,
		Level: level,
	})

	logger := slog.New(handler)
	slog.SetDefault(logger)

	return f, nil
}
