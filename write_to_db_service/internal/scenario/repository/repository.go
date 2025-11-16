package repository

import (
	"context"

	"github.com/Maksim646/load_test/write_to_db_service/internal/models"
)

type SqliteRepository interface {
	SaveRequest(ctx context.Context, requests models.Request) (*models.Request, error)
}

type RedisRepository interface {
	PutRequest(ctx context.Context, key string, request *models.Request)
}
