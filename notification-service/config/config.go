package config

import (
	"log"
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	AppName  string `mapstructure:"APP_NAME"`
	AppPort  string `mapstructure:"APP_PORT"`
	AppDebug bool   `mapstructure:"APP_DEBUG"`

	DBHost     string `mapstructure:"DB_HOST"`
	DBPort     string `mapstructure:"DB_PORT"`
	DBUser     string `mapstructure:"DB_USER"`
	DBPassword string `mapstructure:"DB_PASSWORD"`
	DBName     string `mapstructure:"DB_NAME"`
	DBSSLMode  string `mapstructure:"DB_SSLMODE"`

	JWTSecret string `mapstructure:"JWT_SECRET"`

	RabbitMQURL                string `mapstructure:"RABBITMQ_URL"`
	RabbitMQExchange           string `mapstructure:"RABBITMQ_EXCHANGE"`
	OrderCreatedQueue          string `mapstructure:"ORDER_CREATED_QUEUE"`
	OrderCreatedRoutingKey     string `mapstructure:"ORDER_CREATED_ROUTING_KEY"`
	PaymentCompletedQueue      string `mapstructure:"PAYMENT_COMPLETED_QUEUE"`
	PaymentCompletedRoutingKey string `mapstructure:"PAYMENT_COMPLETED_ROUTING_KEY"`
	PaymentFailedQueue         string `mapstructure:"PAYMENT_FAILED_QUEUE"`
	PaymentFailedRoutingKey    string `mapstructure:"PAYMENT_FAILED_ROUTING_KEY"`
}

func LoadConfig() Config {
	viper.SetConfigFile(".env")
	viper.SetConfigType("env")
	viper.AutomaticEnv()
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	viper.SetDefault("APP_NAME", "notification-service")
	viper.SetDefault("APP_PORT", "8084")
	viper.SetDefault("APP_DEBUG", false)

	viper.SetDefault("DB_HOST", "localhost")
	viper.SetDefault("DB_PORT", "5432")
	viper.SetDefault("DB_USER", "postgres")
	viper.SetDefault("DB_PASSWORD", "replace_me")
	viper.SetDefault("DB_NAME", "notification_service")
	viper.SetDefault("DB_SSLMODE", "disable")

	viper.SetDefault("RABBITMQ_URL", "amqp://guest:replace_me@localhost:5672/")
	viper.SetDefault("RABBITMQ_EXCHANGE", "ecommerce.events")
	viper.SetDefault("ORDER_CREATED_QUEUE", "notification_order_created")
	viper.SetDefault("ORDER_CREATED_ROUTING_KEY", "order.created")
	viper.SetDefault("PAYMENT_COMPLETED_QUEUE", "notification_payment_completed")
	viper.SetDefault("PAYMENT_COMPLETED_ROUTING_KEY", "payment.completed")
	viper.SetDefault("PAYMENT_FAILED_QUEUE", "notification_payment_failed")
	viper.SetDefault("PAYMENT_FAILED_ROUTING_KEY", "payment.failed")

	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			log.Fatalf("failed to read config: %v", err)
		}
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		log.Fatalf("failed to parse config: %v", err)
	}

	if cfg.AppName == "" {
		cfg.AppName = "notification-service"
	}

	return cfg
}
