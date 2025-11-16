package config

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/Maksim646/load_test/pkg/constants"
	"github.com/Maksim646/load_test/pkg/kafka"
	"github.com/Maksim646/load_test/pkg/logger"
	"github.com/Maksim646/load_test/pkg/probes"
	"github.com/Maksim646/load_test/pkg/tracing"
	"github.com/pkg/errors"

	"github.com/spf13/viper"
)

var configPath string

func init() {
	flag.StringVar(&configPath, "config", "", "API Gateway microservice config path")
}

type Config struct {
	ServiceName string          `mapstructure:"serviceName"`
	Logger      *logger.Config  `mapstructure:"logger"`
	KafkaTopics KafkaTopics     `mapstructure:"kafkaTopics"`
	Http        Http            `mapstructure:"http"`
	Grpc        Grpc            `mapstructure:"grpc"`
	Kafka       *kafka.Config   `mapstructure:"kafka"`
	Probes      probes.Config   `mapstructure:"probes"`
	Jaeger      *tracing.Config `mapstructure:"jaeger"`
	Recorder    RecorderConfig  `mapstructure:"recorder"`
}

type Http struct {
	Port                string   `mapstructure:"port"`
	Development         bool     `mapstructure:"development"`
	BasePath            string   `mapstructure:"basePath"`
	DebugHeaders        bool     `mapstructure:"debugHeaders"`
	HttpClientDebug     bool     `mapstructure:"httpClientDebug"`
	DebugErrorsResponse bool     `mapstructure:"debugErrorsResponse"`
	IgnoreLogUrls       []string `mapstructure:"ignoreLogUrls"`
	LoadTestPath        string   `mapstructure:"loadTestPath"`
}

type Grpc struct {
	WriteToDbServicePort string `mapstructure:"writeToDbServicePort"`
}

type KafkaTopics struct {
	RecorderTraffic kafka.TopicConfig `mapstructure:"recorderTraffic"`
}

type RecorderConfig struct {
	DefaultHost string `mapstructure:"defaultHost"`
	DefaultPort int    `mapstructure:"defaultPort"`
}

func InitConfig() (*Config, error) {
	flag.Parse()

	if configPath == "" {
		configPathFromEnv := os.Getenv(constants.ConfigPath)
		if configPathFromEnv != "" {
			configPath = configPathFromEnv
		} else {
			getwd, err := os.Getwd()
			if err != nil {
				return nil, errors.Wrap(err, "os.Getwd")
			}
			getwdNormalized := strings.ReplaceAll(getwd, `\`, `/`)
			getwdNormalized = strings.ReplaceAll(getwdNormalized, "cmd", "")
			configPath = fmt.Sprintf("%s/config/config.yaml", getwdNormalized)
			fmt.Println(configPath)
		}
	}
	cfg := &Config{}

	viper.SetConfigType(constants.Yaml)
	viper.SetConfigFile(configPath)

	viper.AutomaticEnv()
	replacer := strings.NewReplacer(".", "_", "-", "_")
	viper.SetEnvKeyReplacer(replacer)

	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			fmt.Printf("config file not found: %s, will try to use environment variables\n", configPath)
		} else {
			return nil, errors.Wrap(err, "viper.ReadInConfig")
		}
	}

	if err := viper.Unmarshal(cfg); err != nil {
		return nil, errors.Wrap(err, "viper.Unmarshal")
	}

	if httpPort := os.Getenv(constants.HttpPort); httpPort != "" {
		cfg.Http.Port = httpPort
	}
	// KAFKA_BROKERS
	if kafkaBrokers := os.Getenv(constants.KafkaBrokers); kafkaBrokers != "" {
		brokers := splitAndTrim(kafkaBrokers, ",")
		if cfg.Kafka == nil {
			cfg.Kafka = &kafka.Config{}
		}
		cfg.Kafka.Brokers = brokers
	}
	// JAEGER_HOST_PORT
	if jaegerAddr := os.Getenv(constants.JaegerHostPort); jaegerAddr != "" {
		if cfg.Jaeger == nil {
			cfg.Jaeger = &tracing.Config{}
		}
		cfg.Jaeger.HostPort = jaegerAddr
	}
	// READER_SERVICE_PORT
	if writeToDbServicePort := os.Getenv(constants.ReaderServicePort); writeToDbServicePort != "" {
		cfg.Grpc.WriteToDbServicePort = writeToDbServicePort
	}

	applyDefaults(cfg)

	if err := validateConfig(cfg); err != nil {
		return nil, errors.Wrap(err, "validateConfig")
	}

	return cfg, nil
}

func splitAndTrim(s, sep string) []string {
	parts := strings.Split(s, sep)
	var out []string
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func applyDefaults(cfg *Config) {
	if cfg.Http.Port == "" {
		cfg.Http.Port = "8080"
	}
	if cfg.ServiceName == "" {
		cfg.ServiceName = "load_test"
	}
	if cfg.Kafka == nil {
		cfg.Kafka = &kafka.Config{}
	}
	if cfg.Jaeger == nil {
		cfg.Jaeger = &tracing.Config{}
	}
	if cfg.Logger == nil {
		cfg.Logger = &logger.Config{}
	}
}

func validateConfig(cfg *Config) error {

	if cfg.Http.Port == "" {
		return errors.New("http.port is required")
	}
	if cfg.Kafka != nil {
		if len(cfg.Kafka.Brokers) == 0 {
			fmt.Println("warning: kafka.brokers is empty; kafka features will be disabled")
		}
	}
	if cfg.Jaeger != nil && cfg.Jaeger.HostPort == "" {
		fmt.Println("warning: jaeger.hostPort is empty; tracing may be disabled")
	}
	return nil
}
