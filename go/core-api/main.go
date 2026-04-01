package main

import (
	"github.com/rs/zerolog/log"

	"github.com/itcommand/core-api/config"
	"github.com/itcommand/core-api/pkg/database"
	"github.com/itcommand/core-api/pkg/logger"
)

func main() {

	logger.Init()
	log.Info().Msg("Starting IT Command Core API...")

	// Load configuration
	cfg := config.Load()

	// Database connections

	db, err := database.NewPostgresPool(cfg.)
	if err!= nil{
		log.Fatal().Err(err).Msg("Failed to connect to database")
	}
	defer db.Close()
	log.Info().Msg("Database connection established")


	influx :=database.NewInfluxClient(
		cfg.InfluxURL,
		cfg.InfluxToken,
		cfg.InfluxOrg,
		cfg.InfluxBucket,
	)
	defer influx.Client.Close()
	log.Info().Msg("InfluxDB connection established")

	redis := redis.NewClient(cfg.RedisURL)
	defer redis.Close()
	log.Info().Msg("Redis connection established")

	

}
