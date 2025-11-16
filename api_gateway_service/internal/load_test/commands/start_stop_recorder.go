package commands

import (
	"context"
	"sync"

	"github.com/Maksim646/load_test/pkg/logger"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/Maksim646/load_test/api_gateway_service/config"
	"github.com/Maksim646/load_test/api_gateway_service/internal/load_test/dto"
	kafkaClient "github.com/Maksim646/load_test/pkg/kafka"
	"github.com/lqqyt2423/go-mitmproxy/proxy"

	"github.com/opentracing/opentracing-go"
)

const (
	rootCACertPath = "/mnt/c/Users/Максим/Downloads/Strangerthings/load_testing/api_gateway_service/internal/certificates" ///ca.crt
	rootCAKeyPath  = "/mnt/c/Users/Максим/Downloads/Strangerthings/load_testing/api_gateway_service/internal/certificates/ca.key"
)

type RecorderService struct {
	mu            sync.Mutex
	sessions      map[string]*dto.RecorderSession
	servers       map[string]*proxy.Proxy
	cancels       map[string]context.CancelFunc
	producerKafka kafkaClient.Producer
	topic         string
	log           logger.Logger
	cfg           *config.Config
}

type RecordEventRequest struct {
	SessionID string                 `json:"session_id"`
	Method    string                 `json:"method"`
	URL       string                 `json:"url"`
	Headers   map[string]string      `json:"headers"`
	Body      []byte                 `json:"body"`
	Timestamp *timestamppb.Timestamp `json:"timestamp_ms,omitempty"`
	Seq       int64                  `json:"seq,omitempty"`
}

type RecorderCmdHandler interface {
	StartRecorderHandler(ctx context.Context, command *RecorderCommand) error
	StopRecorderHandler(ctx context.Context, command *RecorderCommand) error
}

func NewRecorderService(log logger.Logger, cfg *config.Config, producerKafka kafkaClient.Producer) *RecorderService {
	return &RecorderService{
		sessions:      make(map[string]*dto.RecorderSession),
		servers:       make(map[string]*proxy.Proxy),
		producerKafka: producerKafka,
		cancels:       make(map[string]context.CancelFunc),
		log:           log,
		cfg:           cfg,
		topic:         cfg.KafkaTopics.RecorderTraffic.TopicName,
	}
}

func (s *RecorderService) StartRecorderHandler(ctx context.Context, command *RecorderCommand) error {
	span, ctx := opentracing.StartSpanFromContext(ctx, "startRecorderHandler.Handle")
	defer span.Finish()

	sessionID := command.RecorderDto.SessionID

	s.mu.Lock()
	if _, ok := s.sessions[sessionID]; ok {
		s.mu.Unlock()
		s.log.Errorf("session %s already exists", sessionID)
		return dto.SessionAlreadyExistsError
	}

	session := &dto.RecorderSession{SessionID: sessionID, Host: command.RecorderDto.Host, Port: command.RecorderDto.Port}
	s.sessions[sessionID] = session
	s.mu.Unlock()

	p, cancel, err := s.startProxyServer(session)
	if err != nil {
		s.log.Errorf("failed to start proxy: %w", err)
		cancel()
		s.mu.Lock()
		delete(s.sessions, sessionID)
		s.mu.Unlock()
		return dto.FailedToStartProxyError
	}

	s.mu.Lock()
	s.servers[sessionID] = p
	s.cancels[sessionID] = cancel
	s.mu.Unlock()

	s.log.Printf("[recorder %s] started proxy", sessionID)
	return err
}

func (s *RecorderService) StopRecorderHandler(ctx context.Context, command *RecorderCommand) error {
	sessionID := command.RecorderDto.SessionID

	s.mu.Lock()
	_, sessionExists := s.sessions[sessionID]
	cancel, cancelExists := s.cancels[sessionID]

	if !sessionExists {
		s.mu.Unlock()
		return dto.SessionNotExistsError
	}

	delete(s.sessions, sessionID)
	delete(s.cancels, sessionID)
	delete(s.servers, sessionID)
	s.mu.Unlock()

	if cancelExists {
		s.log.Printf("[recorder %s] cancelling context", sessionID)
		cancel()
	}

	s.log.Printf("[recorder %s] stop signal sent", sessionID)
	return nil
}
