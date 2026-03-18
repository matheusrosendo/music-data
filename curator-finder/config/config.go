package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	SpotifyClientID     string
	SpotifyClientSecret string
	KeywordsFile        string
	PlaylistsOutputDir  string
	MinFollowers        int
	MaxFollowers        int
	Market              string
}

func Load(envPath string) (*Config, error) {
	err := godotenv.Load(envPath)
	if err != nil {
		return nil, fmt.Errorf("error loading .env file: %w", err)
	}

	cfg := &Config{
		SpotifyClientID:     os.Getenv("SPOTIFY_CLIENT_ID"),
		SpotifyClientSecret: os.Getenv("SPOTIFY_CLIENT_SECRET"),
		KeywordsFile:        getEnv("KEYWORDS_FILE", "./keywords.json"),
		PlaylistsOutputDir:  getEnv("PLAYLISTS_OUTPUT_DIR", "./output/playlists"),
		MinFollowers:        getEnvInt("MIN_FOLLOWERS", 50),
		MaxFollowers:        getEnvInt("MAX_FOLLOWERS", 50000),
		Market:              getEnv("MARKET", "US"),
	}

	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

func (c *Config) Validate() error {
	if c.SpotifyClientID == "" {
		return fmt.Errorf("SPOTIFY_CLIENT_ID is required")
	}
	if c.SpotifyClientSecret == "" {
		return fmt.Errorf("SPOTIFY_CLIENT_SECRET is required")
	}
	if c.MinFollowers < 0 {
		return fmt.Errorf("MIN_FOLLOWERS must be >= 0")
	}
	if c.MaxFollowers <= c.MinFollowers {
		return fmt.Errorf("MAX_FOLLOWERS must be > MIN_FOLLOWERS")
	}
	return nil
}

func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

func getEnvInt(key string, defaultValue int) int {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	intValue, err := strconv.Atoi(value)
	if err != nil {
		return defaultValue
	}
	return intValue
}
