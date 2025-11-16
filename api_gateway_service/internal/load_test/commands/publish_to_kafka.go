package commands

import (
	"context"
	"net/url"
	"time"

	kafkaMessages "github.com/Maksim646/load_test/proto/kafka"
	"github.com/segmentio/kafka-go"
	"google.golang.org/protobuf/proto"
)

func (s *RecorderService) RecordEvent(ctx context.Context, event *RecordEventRequest) error {

	decodedBody, err := url.QueryUnescape(string(event.Body))
	if err != nil {
		s.log.WarnMsg("url.QueryUnescape", err)
		decodedBody = string(event.Body)
	}

	recorderedRequest := &kafkaMessages.SaveRequest{
		SessionID: event.SessionID,
		Url:       event.URL,
		Method:    event.Method,
		Headers:   event.Headers,
		Body:      decodedBody,
		Timestamp: event.Timestamp,
	}

	data, err := proto.Marshal(recorderedRequest)
	if err != nil {
		return err
	}

	if s.producerKafka == nil {
		return err
	}

	return s.producerKafka.PublishMessage(ctx, kafka.Message{
		Topic: s.topic,
		Key:   []byte(event.SessionID),
		Value: data,
		Time:  time.Now().UTC(),
	})
}
