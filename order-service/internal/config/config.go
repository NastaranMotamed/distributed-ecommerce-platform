package config

import (
	"fmt"

	"github.com/spf13/viper"
)

type Config struct {
	AppPort         string `mapstructure:"APP_PORT"`
	DBURL           string `mapstructure:"DB_URL"`
	AuthGRPCAddress string `mapstructure:"AUTH_GRPC_ADDRESS"`
	RabbitMQURL     string `mapstructure:"RABBITMQ_URL"`
	JWTSecret       string `mapstructure:"JWT_SECRET"`
}

func LoadConfig() (Config, error) {
	viper.SetConfigFile(".env")
	viper.SetConfigType("env")
	viper.AutomaticEnv()

	viper.SetDefault("APP_PORT", "8082")
	viper.SetDefault("AUTH_GRPC_ADDRESS", "auth-service:50051")
	viper.SetDefault("RABBITMQ_URL", "amqp://guest:replace_me@localhost:5672/")

	// ReadInConfig is optional - env vars can provide config
	_ = viper.ReadInConfig()

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return Config{}, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	// Validate required fields
	if cfg.DBURL == "" {
		return Config{}, fmt.Errorf("DB_URL is required")
	}
	if cfg.JWTSecret == "" {
		return Config{}, fmt.Errorf("JWT_SECRET is required")
	}
	if cfg.RabbitMQURL == "" {
		return Config{}, fmt.Errorf("RABBITMQ_URL is required")
	}

	return cfg, nil
}
