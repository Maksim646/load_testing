package service

import (
	"github.com/Maksim646/load_test/api_gateway_service/config"
	"github.com/Maksim646/load_test/api_gateway_service/internal/load_test/commands"

	// "github.com/Maksim646/load_test/api_gateway_service/internal/load_test/queries"
	kafkaClient "github.com/Maksim646/load_test/pkg/kafka"
	"github.com/Maksim646/load_test/pkg/logger"
)

type LoadTestService struct {
	Commands *commands.LoadTestCommands
	// Queries  *queries.LoadTestQueries
}

func NewLoadTestService(log logger.Logger, cfg *config.Config, kafkaProducer kafkaClient.Producer) *LoadTestService {

	// startRecorderHandler := commands.NewStartRecorderHandler(log, cfg, kafkaProducer)

	// stopRecorderHandler := commands.NewStopRecorderHandler(log, cfg, kafkaProducer)

	RecorderHandler := commands.NewRecorderService(log, cfg, kafkaProducer)

	loadTestCommands := commands.NewLoadTestCommands(RecorderHandler)

	return &LoadTestService{Commands: loadTestCommands}
}
