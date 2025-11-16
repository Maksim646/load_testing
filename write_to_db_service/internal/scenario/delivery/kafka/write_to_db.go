package kafka

import (
	"context"

	"time"

	"github.com/Maksim646/load_test/pkg/tracing"
	kafkaMessages "github.com/Maksim646/load_test/proto/kafka"
	"github.com/Maksim646/load_test/write_to_db_service/internal/scenario/commands"
	"github.com/avast/retry-go"
	"github.com/segmentio/kafka-go"
	"google.golang.org/protobuf/proto"
)

const (
	retryAttempts = 3
	retryDelay    = 300 * time.Millisecond
)

var (
	retryOptions = []retry.Option{retry.Attempts(retryAttempts), retry.Delay(retryDelay), retry.DelayType(retry.BackOffDelay)}
)

func (s *readerMessageProcessor) processSaveRequest(ctx context.Context, r *kafka.Reader, m kafka.Message) {
	ctx, span := tracing.StartKafkaConsumerTracerSpan(ctx, m.Headers, "readerMessageProcessor.processSaveRequest")
	defer span.Finish()

	msg := &kafkaMessages.SaveRequest{}
	if err := proto.Unmarshal(m.Value, msg); err != nil {
		s.log.WarnMsg("proto.Unmarshal", err)
		s.commitErrMessage(ctx, r, m)
		return
	}

	timestamp := msg.Timestamp.AsTime().Unix()

	command := commands.NewWriteToDbCommand(
		msg.SessionID,
		msg.Url,
		msg.Headers,
		msg.Method,
		[]byte(msg.Body),
		timestamp,
	)
	if err := s.v.StructCtx(ctx, command); err != nil {
		s.log.WarnMsg("validate", err)
		s.commitErrMessage(ctx, r, m)
		return
	}

	if err := retry.Do(func() error {
		return s.ws.Commands.WriteToDb.Handle(ctx, command)
	}, append(retryOptions, retry.Context(ctx))...); err != nil {
		s.log.WarnMsg("SaveRequest.Handle", err)
		return
	}

	s.commitMessage(ctx, r, m)
}
