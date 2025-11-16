package commands

import (
	"context"

	"github.com/Maksim646/load_test/pkg/logger"
	"github.com/Maksim646/load_test/write_to_db_service/config"
	"github.com/Maksim646/load_test/write_to_db_service/internal/models"
	"github.com/Maksim646/load_test/write_to_db_service/internal/scenario/repository"
	"github.com/opentracing/opentracing-go"
)

type WriteToDbCommandsCmdHandler interface {
	Handle(ctx context.Context, cmd *WriteToDbCommand) error
}

type writeToDbHandler struct {
	log        logger.Logger
	cfg        *config.Config
	sqliteRepo repository.SqliteRepository
	redisRepo  repository.RedisRepository
}

func NewWriteToDbHandler(log logger.Logger, cfg *config.Config, sqliteRepo repository.SqliteRepository, redisRepo repository.RedisRepository) *writeToDbHandler {
	return &writeToDbHandler{
		log:        log,
		cfg:        cfg,
		sqliteRepo: sqliteRepo,
		redisRepo:  redisRepo,
	}
}

func (h *writeToDbHandler) Handle(ctx context.Context, cmd *WriteToDbCommand) error {
	span, ctx := opentracing.StartSpanFromContext(ctx, "saveRequestHandler.Handle")
	defer span.Finish()

	request := models.Request{
		SessionID: cmd.SessionID,
		Url:       cmd.Url,
		Headers:   cmd.Headers,
		Method:    cmd.Method,
		Body:      cmd.Body,
		Timestamp: cmd.Timestamp,
	}

	savedRequest, err := h.sqliteRepo.SaveRequest(ctx, request)
	if err != nil {
		return err
	}

	h.redisRepo.PutRequest(ctx, savedRequest.SessionID, savedRequest)

	return err
}
