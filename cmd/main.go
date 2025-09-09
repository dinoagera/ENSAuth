package main

import (
	"authservice/internal/api"
	"authservice/internal/config"
	"authservice/internal/logger"
)

func main() {
	log := logger.InitLogger()
	cfg := config.InitConfig(log)
	api := api.InitApi(log, cfg)
	api.StartServer()
}
