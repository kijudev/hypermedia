// Package config holds this app's settings.
package config

import (
	"fmt"

	"hypermedia/pkg/config"
)

type AppMode string

const (
	AppModeDev  AppMode = "dev"
	AppModeProd AppMode = "prod"
)

type Config struct {
	AppMode    AppMode
	ServerAddr string
	DBPath     string
}

func Load() (Config, error) {
	env, err := config.FromOS(".env")
	if err != nil {
		return Config{}, err
	}

	cfg := Config{
		AppMode:    config.OneOf(env, "APP_MODE", AppModeDev, AppModeDev, AppModeProd),
		ServerAddr: env.String("SERVER_ADDR", ":8080"),
		DBPath:     env.String("DB_PATH", "app.db"),
	}

	if err := env.Err(); err != nil {
		return Config{}, fmt.Errorf("config:\n%w", err)
	}

	return cfg, nil
}
