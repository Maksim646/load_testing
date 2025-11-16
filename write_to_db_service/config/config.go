package config

import (
	"flag"
	"fmt"
	"os"

	"github.com/Maksim646/load_test/pkg/constants"
	"github.com/Maksim646/load_test/pkg/kafka"
	kafkaClient "github.com/Maksim646/load_test/pkg/kafka"
	"github.com/Maksim646/load_test/pkg/logger"
	"github.com/Maksim646/load_test/pkg/probes"
	"github.com/Maksim646/load_test/pkg/redis"
	"github.com/Maksim646/load_test/pkg/sqlite"
	"github.com/Maksim646/load_test/pkg/tracing"
	"github.com/pkg/errors"
	"github.com/spf13/viper"
)

var configPath string

func init() {
	flag.StringVar(&configPath, "config", "", "Reader microservice config path")
}

type Config struct {
	ServiceName     string              `mapstructure:"serviceName"`
	Logger          *logger.Config      `mapstructure:"logger"`
	KafkaTopics     KafkaTopics         `mapstructure:"kafkaTopics"`
	GRPC            GRPC                `mapstructure:"grpc"`
	Kafka           *kafkaClient.Config `mapstructure:"kafka"`
	Redis           *redis.Config       `mapstructure:"redis"`
	SqliteDBPath    *sqlite.Config      `mapstructure:"sqlite"`
	Probes          probes.Config       `mapstructure:"probes"`
	ServiceSettings ServiceSettings     `mapstructure:"serviceSettings"`
	Jaeger          *tracing.Config     `mapstructure:"jaeger"`
}

type GRPC struct {
	Port        string `mapstructure:"port"`
	Development bool   `mapstructure:"development"`
}

type KafkaTopics struct {
	RecorderTraffic kafka.TopicConfig `mapstructure:"recorderTraffic"`
}

type ServiceSettings struct {
	RedisRequestPrefixKey string `mapstructure:"redisRequestPrefixKey"`
}

func InitConfig() (*Config, error) {
	if configPath == "" {
		configPathFromEnv := os.Getenv(constants.ConfigPath)
		if configPathFromEnv != "" {
			configPath = configPathFromEnv
		} else {
			getwd, err := os.Getwd()
			if err != nil {
				return nil, errors.Wrap(err, "os.Getwd")
			}
			configPath = fmt.Sprintf("%s/config/config.yaml", getwd)
		}
	}

	cfg := &Config{}

	viper.SetConfigType(constants.Yaml)
	viper.SetConfigFile(configPath)

	if err := viper.ReadInConfig(); err != nil {
		return nil, errors.Wrap(err, "viper.ReadInConfig")
	}

	if err := viper.Unmarshal(cfg); err != nil {
		return nil, errors.Wrap(err, "viper.Unmarshal")
	}

	grpcPort := os.Getenv(constants.GrpcPort)
	if grpcPort != "" {
		cfg.GRPC.Port = grpcPort
	}
	redisAddr := os.Getenv(constants.RedisAddr)
	if redisAddr != "" {
		cfg.Redis.Addr = redisAddr
	}
	kafkaBrokers := os.Getenv(constants.KafkaBrokers)
	if kafkaBrokers != "" {
		cfg.Kafka.Brokers = []string{kafkaBrokers}
	}
	jaegerAddr := os.Getenv(constants.JaegerHostPort)
	if jaegerAddr != "" {
		cfg.Jaeger.HostPort = jaegerAddr
	}

	return cfg, nil
}
