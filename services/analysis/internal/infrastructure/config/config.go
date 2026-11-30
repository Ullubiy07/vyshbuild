package config

import (
	"errors"
	"os"

	"analysis/internal/app"
)

func Load() (app.Config, error) {
	config := app.Config{}

	if config.StorageDir = os.Getenv("STORAGE_DIR"); config.StorageDir == "" {
		return app.Config{}, errors.New("environment variable STORAGE_DIR is not provided")
	}
	if config.Port = os.Getenv("SERVER_PORT"); config.Port == "" {
		return app.Config{}, errors.New("environment variable SERVER_PORT is not provided")
	}
	if config.StoreURL = os.Getenv("STORE_URL"); config.StoreURL == "" {
		return app.Config{}, errors.New("environment variable STORE_URL is not provided")
	}
	return config, nil
}
