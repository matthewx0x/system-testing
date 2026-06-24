package config

import (
	"fmt"
	"os"
	"time"
)

type Config struct {
	Port            string
	JWTSecret       string
	UserSvcURL      string
	SessionLifetime time.Duration
	CORSOrigin      string
}

func Load() (Config, error) {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		return Config{}, fmt.Errorf("JWT_SECRET is required")
	}

	userSvcURL := os.Getenv("USER_SVC_URL")
	if userSvcURL == "" {
		userSvcURL = "http://user-svc:9001"
	}

	sessionLifetime := 8 * time.Hour
	if raw := os.Getenv("SESSION_LIFETIME"); raw != "" {
		parsed, err := time.ParseDuration(raw)
		if err != nil {
			return Config{}, fmt.Errorf("SESSION_LIFETIME: %w", err)
		}
		sessionLifetime = parsed
	}

	corsOrigin := os.Getenv("CORS_ORIGIN")
	if corsOrigin == "" {
		corsOrigin = "http://localhost:5173"
	}

	return Config{
		Port:            port,
		JWTSecret:       jwtSecret,
		UserSvcURL:      userSvcURL,
		SessionLifetime: sessionLifetime,
		CORSOrigin:      corsOrigin,
	}, nil
}
