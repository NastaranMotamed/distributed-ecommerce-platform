package config

import "errors"

type Config struct {
	AppName  string `mapstructure:"APP_NAME"`
	AppPort  string `mapstructure:"APP_PORT"`
	AppDebug bool   `mapstructure:"APP_DEBUG"`

	DBURL string `mapstructure:"DB_URL"`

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

// LoadConfig reads an optional service-local .env file, overridden by process env.
func LoadConfig() (Config, error) { return loadConfig(".env") }

func loadConfig(path string) (Config, error) {
	var cfg Config
	if err := readConfig(path, &cfg, map[string]any{
		"APP_PORT":                      "8084",
		"APP_NAME":                      "notification-service",
		"APP_DEBUG":                     false,
		"DB_HOST":                       "localhost",
		"DB_PORT":                       "5432",
		"DB_USER":                       "postgres",
		"DB_NAME":                       "notification_service",
		"DB_SSLMODE":                    "disable",
		"RABBITMQ_EXCHANGE":             "ecommerce.events",
		"ORDER_CREATED_QUEUE":           "notification_order_created",
		"ORDER_CREATED_ROUTING_KEY":     "order.created",
		"PAYMENT_COMPLETED_ROUTING_KEY": "payment.completed",
		"PAYMENT_FAILED_ROUTING_KEY":    "payment.failed",
		"PAYMENT_COMPLETED_QUEUE":       "notification_payment_completed",
		"PAYMENT_FAILED_QUEUE":          "notification_payment_failed",
	}); err != nil {
		return Config{}, err
	}
	if err := port("APP_PORT", cfg.AppPort); err != nil {
		return Config{}, err
	}
	if err := jwtSecret(cfg.JWTSecret); err != nil {
		return Config{}, err
	}
	if cfg.DBURL != "" {
		if err := endpoint("DB_URL", cfg.DBURL, "postgres", "postgresql"); err != nil {
			return Config{}, err
		}
	} else {
		for _, field := range []struct{ key, value string }{
			{"DB_HOST", cfg.DBHost}, {"DB_USER", cfg.DBUser}, {"DB_PASSWORD", cfg.DBPassword}, {"DB_NAME", cfg.DBName},
		} {
			if err := required(field.key, field.value); err != nil {
				return Config{}, err
			}
		}
		if err := port("DB_PORT", cfg.DBPort); err != nil {
			return Config{}, err
		}
		switch cfg.DBSSLMode {
		case "disable", "allow", "prefer", "require", "verify-ca", "verify-full":
		default:
			return Config{}, errors.New("DB_SSLMODE is invalid")
		}
	}
	if err := endpoint("RABBITMQ_URL", cfg.RabbitMQURL, "amqp", "amqps"); err != nil {
		return Config{}, err
	}
	if err := required("APP_NAME", cfg.AppName); err != nil {
		return Config{}, err
	}
	if err := required("RABBITMQ_EXCHANGE", cfg.RabbitMQExchange); err != nil {
		return Config{}, err
	}
	if err := required("ORDER_CREATED_QUEUE", cfg.OrderCreatedQueue); err != nil {
		return Config{}, err
	}
	if err := required("ORDER_CREATED_ROUTING_KEY", cfg.OrderCreatedRoutingKey); err != nil {
		return Config{}, err
	}
	if err := required("PAYMENT_COMPLETED_ROUTING_KEY", cfg.PaymentCompletedRoutingKey); err != nil {
		return Config{}, err
	}
	if err := required("PAYMENT_FAILED_ROUTING_KEY", cfg.PaymentFailedRoutingKey); err != nil {
		return Config{}, err
	}
	if err := required("PAYMENT_COMPLETED_QUEUE", cfg.PaymentCompletedQueue); err != nil {
		return Config{}, err
	}
	if err := required("PAYMENT_FAILED_QUEUE", cfg.PaymentFailedQueue); err != nil {
		return Config{}, err
	}
	return cfg, nil
}
