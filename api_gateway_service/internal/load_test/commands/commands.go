package commands

import (
	"github.com/Maksim646/load_test/api_gateway_service/internal/load_test/dto"
)

type LoadTestCommands struct {
	Recorder RecorderCmdHandler
}

func NewLoadTestCommands(
	recorder RecorderCmdHandler,
) *LoadTestCommands {
	return &LoadTestCommands{
		Recorder: recorder,
	}
}

type RecorderCommand struct {
	RecorderDto *dto.RecorderSession
}

func NewRecorderCommand(recorderDto *dto.RecorderSession) *RecorderCommand {
	return &RecorderCommand{RecorderDto: recorderDto}
}
