package repository

import (
	"context"
	"encoding/json"

	"github.com/Maksim646/load_test/pkg/logger"
	"github.com/Maksim646/load_test/write_to_db_service/config"
	"github.com/Maksim646/load_test/write_to_db_service/internal/models"
	"github.com/go-redis/redis/v8"
	"github.com/opentracing/opentracing-go"
)

const (
	redisRequestPrefixKey = "reader:request"
)

type redisRepository struct {
	log         logger.Logger
	cfg         *config.Config
	redisClient redis.UniversalClient
}

func NewRedisRepository(log logger.Logger, cfg *config.Config, redisClient redis.UniversalClient) *redisRepository {
	return &redisRepository{log: log, cfg: cfg, redisClient: redisClient}
}

func (r *redisRepository) PutRequest(ctx context.Context, key string, request *models.Request) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "redisRepository.PutRequest")
	defer span.Finish()

	requestBytes, err := json.Marshal(request)
	if err != nil {
		r.log.WarnMsg("json.Marshal", err)
		return
	}

	if err := r.redisClient.HSetNX(ctx, r.getRedisRequestPrefixKey(), key, requestBytes).Err(); err != nil {
		r.log.WarnMsg("redisClient.HSetNX", err)
		return
	}
	r.log.Debugf("HSetNX prefix: %s, key: %s", r.getRedisRequestPrefixKey(), key)
}

func (r *redisRepository) getRedisRequestPrefixKey() string {
	if r.cfg.ServiceSettings.RedisRequestPrefixKey != "" {
		return r.cfg.ServiceSettings.RedisRequestPrefixKey
	}

	return redisRequestPrefixKey
}
