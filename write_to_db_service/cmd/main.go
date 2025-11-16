package main

import (
	"flag"
	"log"

	"github.com/Maksim646/load_test/pkg/logger"
	"github.com/Maksim646/load_test/write_to_db_service/config"
	"github.com/Maksim646/load_test/write_to_db_service/internal/server"
)

func main() {
	flag.Parse()

	cfg, err := config.InitConfig()
	if err != nil {
		log.Fatal(err)
	}

	appLogger := logger.NewAppLogger(cfg.Logger)
	appLogger.InitLogger()
	appLogger.WithName("WriteToDbService")

	s := server.NewServer(appLogger, cfg)
	appLogger.Fatal(s.Run())
}
