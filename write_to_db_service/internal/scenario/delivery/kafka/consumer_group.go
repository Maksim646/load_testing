package kafka

import (
	"context"
	"sync"

	"github.com/Maksim646/load_test/pkg/logger"
	"github.com/Maksim646/load_test/write_to_db_service/config"
	"github.com/Maksim646/load_test/write_to_db_service/internal/scenario/service"
	"github.com/go-playground/validator"
	"github.com/segmentio/kafka-go"
)

const (
	PoolSize = 30
)

type readerMessageProcessor struct {
	log logger.Logger
	cfg *config.Config
	v   *validator.Validate
	ws  *service.WriteToDbService
}

func NewReaderMessageProcessor(log logger.Logger, cfg *config.Config, v *validator.Validate, ws *service.WriteToDbService) *readerMessageProcessor {
	return &readerMessageProcessor{log: log, cfg: cfg, v: v, ws: ws}
}

func (s *readerMessageProcessor) ProcessMessages(ctx context.Context, r *kafka.Reader, wg *sync.WaitGroup, workerID int) {
	defer wg.Done()

	for {
		select {
		case <-ctx.Done():
			return
		default:
		}

		m, err := r.FetchMessage(ctx)
		if err != nil {
			s.log.Warnf("workerID: %v, err: %v", workerID, err)
			continue
		}

		s.logProcessMessage(m, workerID)

		switch m.Topic {
		case s.cfg.KafkaTopics.RecorderTraffic.TopicName:
			s.processSaveRequest(ctx, r, m)
		}
	}
}
