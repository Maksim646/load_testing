package server

import (
	"context"
	"database/sql"
	"io/ioutil"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/Maksim646/load_test/pkg/interceptors"
	kafkaClient "github.com/Maksim646/load_test/pkg/kafka"
	"github.com/Maksim646/load_test/pkg/logger"
	redisClient "github.com/Maksim646/load_test/pkg/redis"
	"github.com/Maksim646/load_test/pkg/sqlite"
	"github.com/Maksim646/load_test/pkg/tracing"
	"github.com/Maksim646/load_test/write_to_db_service/config"
	readerKafka "github.com/Maksim646/load_test/write_to_db_service/internal/scenario/delivery/kafka"
	"github.com/Maksim646/load_test/write_to_db_service/internal/scenario/repository"
	"github.com/Maksim646/load_test/write_to_db_service/internal/scenario/service"
	"github.com/go-playground/validator"
	"github.com/go-redis/redis/v8"
	"github.com/opentracing/opentracing-go"
	"github.com/pkg/errors"
	"github.com/segmentio/kafka-go"
)

type server struct {
	log          logger.Logger
	cfg          *config.Config
	validator    *validator.Validate
	kafkaConn    *kafka.Conn
	im           interceptors.InterceptorManager
	sqliteClient *sql.DB
	redisClient  redis.UniversalClient
	ws           *service.WriteToDbService
}

func NewServer(log logger.Logger, cfg *config.Config) *server {
	return &server{
		log:       log,
		cfg:       cfg,
		validator: validator.New(),
	}
}

func (s *server) Run() error {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGINT)
	defer cancel()

	s.im = interceptors.NewInterceptorManager(s.log)

	sqliteDB, err := sqlite.NewSQLiteConn(ctx, s.cfg.SqliteDBPath.DBPath)
	if err != nil {
		return errors.Wrap(err, "NewSQLiteConn")
	}
	defer sqliteDB.Close()
	s.sqliteClient = sqliteDB
	s.log.Info("sqlite was connected")

	migrationSQL, err := ioutil.ReadFile(s.cfg.SqliteDBPath.MigrationPath)
	if err != nil {
		log.Fatalf("failed to read migration file: %v", err)
	}

	_, err = sqliteDB.Exec(string(migrationSQL))
	if err != nil {
		log.Fatalf("failed to apply migration: %v", err)
	}

	s.redisClient = redisClient.NewUniversalRedisClient(s.cfg.Redis)
	defer s.redisClient.Close() // nolint: errcheck
	s.log.Infof("Redis connected: %+v", s.redisClient.PoolStats())

	sqliteRepo := repository.NewSqliteRepository(s.log, s.cfg, s.sqliteClient)
	redisRepo := repository.NewRedisRepository(s.log, s.cfg, s.redisClient)

	s.ws = service.NewWriteToDbService(s.log, s.cfg, sqliteRepo, redisRepo)

	readerMessageProcessor := readerKafka.NewReaderMessageProcessor(s.log, s.cfg, s.validator, s.ws)
	s.log.Info("Starting Writer Kafka consumers")

	cg := kafkaClient.NewConsumerGroup(s.cfg.Kafka.Brokers, s.cfg.Kafka.GroupID, s.log)
	go cg.ConsumeTopic(ctx, s.getConsumerGroupTopics(), readerKafka.PoolSize, readerMessageProcessor.ProcessMessages)

	if err := s.connectKafkaBrokers(ctx); err != nil {
		return errors.Wrap(err, "s.connectKafkaBrokers")
	}
	defer s.kafkaConn.Close() // nolint: errcheck

	s.runHealthCheck(ctx)

	if s.cfg.Jaeger.Enable {
		tracer, closer, err := tracing.NewJaegerTracer(s.cfg.Jaeger)
		if err != nil {
			return err
		}
		defer closer.Close() // nolint: errcheck
		opentracing.SetGlobalTracer(tracer)
	}

	closeGrpcServer, grpcServer, err := s.newReaderGrpcServer()
	if err != nil {
		return errors.Wrap(err, "NewScmGrpcServer")
	}
	defer closeGrpcServer() // nolint: errcheck

	<-ctx.Done()
	grpcServer.GracefulStop()
	return nil

}
