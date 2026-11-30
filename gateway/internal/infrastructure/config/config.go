package config

import (
	"errors"
	"os"

	"gateway/internal/app"
)

func Load() (app.Config, error) {
	config := app.Config{}

	if config.Port = os.Getenv("SERVER_PORT"); config.Port == "" {
		return app.Config{}, errors.New("environment variable SERVER_PORT is not provided")
	}
	if config.StoreURL = os.Getenv("STORE_URL"); config.StoreURL == "" {
		return app.Config{}, errors.New("environment variable STORE_URL is not provided")
	}
	if config.AnalysisURL = os.Getenv("ANALYSIS_URL"); config.AnalysisURL == "" {
		return app.Config{}, errors.New("environment variable ANALYSIS_URL is not provided")
	}
	return config, nil
}
