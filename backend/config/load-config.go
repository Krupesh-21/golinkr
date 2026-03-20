package config

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "github.com/joho/godotenv/autoload"
)

type Config struct {
	Port             string
	JWTAccessSecret  string
	JWTRefreshSecret string
	AccessTokenTTL   time.Duration
	RefreshTokenTTL  time.Duration
	DBPath           string
	Issuer           string
}

func LoadConfig() (*Config, error) {
	accessTokenTTLStr := os.Getenv("ACCESS_TOKEN_TTL")
	if accessTokenTTLStr == "" {
		return nil, fmt.Errorf("ACCESS_TOKEN_TTL is not set")
	}
	accessTokenTTL, err := time.ParseDuration(accessTokenTTLStr)
	if err != nil {
		return nil, fmt.Errorf("invalid ACCESS_TOKEN_TTL: %w", err)
	}

	refreshTokenTTLStr := os.Getenv("REFRESH_TOKEN_TTL")
	if refreshTokenTTLStr == "" {
		return nil, fmt.Errorf("REFRESH_TOKEN_TTL is not set")
	}
	refreshTokenTTL, err := time.ParseDuration(refreshTokenTTLStr)
	if err != nil {
		return nil, fmt.Errorf("invalid REFRESH_TOKEN_TTL: %w", err)
	}

	if accessTokenTTL == 0 {
		accessTokenTTL = 15 * time.Minute
	}
	if refreshTokenTTL == 0 {
		refreshTokenTTL = 7 * 24 * time.Hour
	}

	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = filepath.Join("data", "golinkr.db")
	}

	cfg := &Config{
		Port:             os.Getenv("PORT"),
		JWTAccessSecret:  os.Getenv("JWT_ACCESS_SECRET"),
		JWTRefreshSecret: os.Getenv("JWT_REFRESH_SECRET"),
		AccessTokenTTL:   accessTokenTTL,  // time.Duration
		RefreshTokenTTL:  refreshTokenTTL, // time.Duration
		DBPath:           dbPath,
		Issuer:           os.Getenv("JWT_ISSUER"),
	}

	return cfg, nil
}
