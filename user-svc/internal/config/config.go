package config

import (
	"fmt"
	"os"
)

type Config struct {
	Port     string
	MongoURI string
}

func Load() (Config, error) {
	port := os.Getenv("PORT")
	if port == "" {
		port = "9001"
	}

	mongoURI := os.Getenv("MONGO_URI")
	if mongoURI == "" {
		return Config{}, fmt.Errorf("MONGO_URI is required")
	}

	return Config{
		Port:     port,
		MongoURI: mongoURI,
	}, nil
}
