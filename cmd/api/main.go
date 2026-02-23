package main

import (
	"github.com/gin-gonic/gin"
	"github.com/vishra0/relay/internal/config"
	"github.com/vishra0/relay/internal/database"
	"github.com/vishra0/relay/internal/logger"
)

func main() {
	log := logger.New()
	cfg, err := config.Load()
	if err != nil {
		log.Fatal().Err(err).Msg("failed to load config")
	}
	db, err := database.New(cfg.Database)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to connect to database")
	}
	mainDB, err := db.DB()
	if err != nil {
		log.Fatal().Err(err).Msg("failed to get database connection")
	}
	defer mainDB.Close()
	gin.SetMode(cfg.Server.GinMode)
	log.Info().Msg("starting server")
}
