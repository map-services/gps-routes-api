package main

import (
	"log/slog"
	"os"

	"github.com/joho/godotenv"

	"github.com/map-services/gps-routes-api/cmds"
	"github.com/map-services/gps-routes-api/internal/logging"
)

func main() {
	var logLevelVar slog.LevelVar

	handler := slog.NewJSONHandler(
		os.Stderr,
		&slog.HandlerOptions{
			Level:       &logLevelVar,
			AddSource:   true,
			ReplaceAttr: logging.ReplaceAttr,
		},
	)
	logger := slog.New(handler)
	slog.SetDefault(logger)
	logging.BridgeStandardLog(handler)

	if err := godotenv.Load(); err != nil {
		logger.Warn("No .env file found")
	}

	// Watch for LOG_LEVEL env var and adjust dynamically.
	logLevelVar.Set(logging.ParseLogLevel(os.Getenv("LOG_LEVEL")))

	if err := cmds.NewRootCmd().Execute(); err != nil {
		logger.Error("Failed to execute command", "error", err)
		os.Exit(1)
	}
}
