package config

import (
	"go-ms-template/pkg/env"

	"github.com/joho/godotenv"
)

// G is the Global configuration instance
// loaded only once and used throughout the application
var G global = global{}

func Load(name, version string) *global {
	// Load .env file if present
	godotenv.Load()

	// Automatic binding based on `env` and `default` struct tags
	if err := env.BindEnv(&G); err != nil {
		panic(err)
	}

	// Manual overrides (no tags)
	G.App.Name = name
	G.App.Version = version

	return &G
}
