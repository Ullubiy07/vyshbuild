package main

import (
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/lmittmann/tint"

	"analysis/internal/app"
	"analysis/internal/infrastructure/config"
)

func main() {
	logger := slog.New(tint.NewTextHandler(os.Stdout, &tint.Options{
		Level:      slog.LevelDebug,
		TimeFormat: "[" + time.TimeOnly + "]",
		ReplaceAttr: func(groups []string, attr slog.Attr) slog.Attr {
			switch attr.Key {
			case slog.LevelKey, slog.MessageKey, slog.SourceKey:
				return attr
			default:
				return tint.Attr(245, attr)
			}
		},
	}))

	config, err := config.Load()
	if err != nil {
		logger.Error("Config load failed", "error", err)
		os.Exit(1)
	}
	app := app.NewApp(logger, config)

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	startErr := make(chan error, 1)
	go func() {
		startErr <- app.Start()
	}()

	select {
	case err := <-startErr:
		if err != nil {
			logger.Error("App start failed", "error", err)
			os.Exit(1)
		}
		return
	case <-stop:
	}

	if err := app.Shutdown(); err != nil {
		logger.Error("App shutdown failed", "error", err)
		os.Exit(1)
	}
}
