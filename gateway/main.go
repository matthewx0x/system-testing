package main

import (
	"log"
	"time"

	"system-demo/gateway/internal/auth"
	"system-demo/gateway/internal/client"
	"system-demo/gateway/internal/config"
	"system-demo/gateway/internal/handler"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	users := client.NewUserSvcClient(cfg.UserSvcURL)
	tokens := auth.NewTokenManager(cfg.JWTSecret, cfg.SessionLifetime)
	h := handler.New(users, tokens)

	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{cfg.CORSOrigin},
		AllowMethods:     []string{"GET", "POST", "OPTIONS"},
		AllowHeaders:     []string{"Content-Type"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	h.RegisterRoutes(r)

	log.Printf("gateway listening on :%s", cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatalf("server: %v", err)
	}
}
