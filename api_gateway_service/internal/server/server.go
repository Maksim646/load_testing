package server

import (
	"context"
	"fmt"

	"github.com/Maksim646/load_test/api_gateway_service/config"

	v1 "github.com/Maksim646/load_test/api_gateway_service/internal/load_test/delivery/http/v1"
	"github.com/Maksim646/load_test/api_gateway_service/internal/load_test/service"
	"github.com/Maksim646/load_test/api_gateway_service/internal/middlewares"

	"github.com/Maksim646/load_test/pkg/interceptors"
	"github.com/Maksim646/load_test/pkg/kafka"
	"github.com/Maksim646/load_test/pkg/logger"

	"os"
	"os/signal"
	"syscall"

	"github.com/go-playground/validator"
	"github.com/labstack/echo/v4"
)

type server struct {
	log  logger.Logger
	cfg  *config.Config
	v    *validator.Validate
	mw   middlewares.MiddlewareManager
	im   interceptors.InterceptorManager
	echo *echo.Echo
	ps   *service.LoadTestService
}

func NewServer(log logger.Logger, cfg *config.Config) *server {
	return &server{log: log, cfg: cfg, echo: echo.New(), v: validator.New()}
}

func (s *server) Run() error {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGINT)
	defer cancel()

	s.mw = middlewares.NewMiddlewareManager(s.log, s.cfg)
	s.im = interceptors.NewInterceptorManager(s.log)
	s.mw = middlewares.NewMiddlewareManager(s.log, s.cfg)

	kafkaProducer := kafka.NewProducer(s.log, s.cfg.Kafka.Brokers)
	defer kafkaProducer.Close()

	kafkaProducer.CreateTopicIfNotExists(s.cfg.KafkaTopics.RecorderTraffic.TopicName, s.cfg.KafkaTopics.RecorderTraffic.Partitions, s.cfg.KafkaTopics.RecorderTraffic.ReplicationFactor)

	s.ps = service.NewLoadTestService(s.log, s.cfg, kafkaProducer)

	fmt.Println(s.echo.Group(s.cfg.Http.LoadTestPath))
	loadTestHandlers := v1.NewLoadTestHandlers(s.echo.Group(s.cfg.Http.LoadTestPath), s.log, s.cfg, s.ps, s.v)
	loadTestHandlers.MapRoutes()

	go func() {
		if err := s.runHttpServer(); err != nil {
			s.log.Errorf(" s.runHttpServer: %v", err)
			cancel()
		}
	}()
	s.log.Infof("API Gateway is listening on PORT: %s", s.cfg.Http.Port)

	s.runHealthCheck(ctx)

	<-ctx.Done()
	if err := s.echo.Server.Shutdown(ctx); err != nil {
		s.log.WarnMsg("echo.Server.Shutdown", err)
	}

	return nil
}
