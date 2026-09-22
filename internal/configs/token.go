package configs

import (
	"os"
	"time"
)

type TokenConfig struct {
	JWTSecret  string
	AccessTTL  time.Duration
	RefreshTTL time.Duration
}

func Token() TokenConfig {
	return TokenConfig{
		JWTSecret:  os.Getenv("JWT_SECRET"),
		AccessTTL:  durationEnv("ACCESS_TTL", 15*time.Minute),
		RefreshTTL: durationEnv("REFRESH_TTL", 30*24*time.Hour),
	}
}

func durationEnv(name string, def time.Duration) time.Duration {
	v, err := time.ParseDuration(os.Getenv(name))
	if err != nil {
		return def
	}
	return v
}
