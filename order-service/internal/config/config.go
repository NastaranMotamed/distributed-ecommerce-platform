package config

type Config struct {
	CatalogGRPCAddress string `mapstructure:"CATALOG_GRPC_ADDRESS"`
	AppDebug           bool   `mapstructure:"APP_DEBUG"`
	AppPort            string `mapstructure:"APP_PORT"`
	DBURL              string `mapstructure:"DB_URL"`
	AuthGRPCAddress    string `mapstructure:"AUTH_GRPC_ADDRESS"`
	RabbitMQURL        string `mapstructure:"RABBITMQ_URL"`
	RabbitMQExchange   string `mapstructure:"RABBITMQ_EXCHANGE"`
	JWTSecret          string `mapstructure:"JWT_SECRET"`
}

// LoadConfig reads an optional service-local .env file, overridden by process env.
func LoadConfig() (Config, error) { return loadConfig(".env") }

func loadConfig(path string) (Config, error) {
	var cfg Config
	if err := readConfig(path, &cfg, map[string]any{
		"CATALOG_GRPC_ADDRESS": "localhost:50052",
		"APP_PORT":             "8082",
		"AUTH_GRPC_ADDRESS":    "localhost:50051",
		"RABBITMQ_EXCHANGE":    "ecommerce.events",
	}); err != nil {
		return Config{}, err
	}
	if err := port("APP_PORT", cfg.AppPort); err != nil {
		return Config{}, err
	}
	if err := jwtSecret(cfg.JWTSecret); err != nil {
		return Config{}, err
	}
	if err := endpoint("DB_URL", cfg.DBURL, "postgres", "postgresql"); err != nil {
		return Config{}, err
	}
	if err := endpoint("RABBITMQ_URL", cfg.RabbitMQURL, "amqp", "amqps"); err != nil {
		return Config{}, err
	}
	if err := required("RABBITMQ_EXCHANGE", cfg.RabbitMQExchange); err != nil {
		return Config{}, err
	}
	if err := grpcAddress(cfg.AuthGRPCAddress); err != nil {
		return Config{}, err
	}
	if err := grpcAddress(cfg.CatalogGRPCAddress); err != nil {
		return Config{}, err
	}
	return cfg, nil
}
