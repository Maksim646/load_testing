package service

import (
	"github.com/Maksim646/load_test/pkg/logger"
	"github.com/Maksim646/load_test/write_to_db_service/config"
	"github.com/Maksim646/load_test/write_to_db_service/internal/scenario/commands"
	"github.com/Maksim646/load_test/write_to_db_service/internal/scenario/repository"
)

type WriteToDbService struct {
	Commands *commands.WriteToDbCommands
	//Queries *queries.WriteToDbQueries
}

func NewWriteToDbService(
	log logger.Logger,
	cfg *config.Config,
	sqliteRepo repository.SqliteRepository,
	redisRepo repository.RedisRepository,
) *WriteToDbService {

	writeToDbHandler := commands.NewWriteToDbHandler(log, cfg, sqliteRepo, redisRepo)

	writeToDbCommands := commands.NewWriteToDbCommands(writeToDbHandler)

	return &WriteToDbService{
		Commands: writeToDbCommands,
	}
}
