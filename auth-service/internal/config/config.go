package config

type Config struct {
	AppDebug  bool   `mapstructure:"APP_DEBUG"`
	AppPort   string `mapstructure:"APP_PORT"`
	GRPCPort  string `mapstructure:"GRPC_PORT"`
	DBURL     string `mapstructure:"DB_URL"`
	JWTSecret string `mapstructure:"JWT_SECRET"`
}

// LoadConfig reads an optional service-local .env file, overridden by process env.
func LoadConfig() (Config, error) { return loadConfig(".env") }

func loadConfig(path string) (Config, error) {
	var cfg Config
	if err := readConfig(path, &cfg, map[string]any{
		"APP_PORT":  "8081",
		"GRPC_PORT": "50051",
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
	if err := port("GRPC_PORT", cfg.GRPCPort); err != nil {
		return Config{}, err
	}
	return cfg, nil
}
