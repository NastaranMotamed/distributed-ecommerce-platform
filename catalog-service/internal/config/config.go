package config

type Config struct {
	AppPort   string `mapstructure:"APP_PORT"`
	GRPCPort  string `mapstructure:"GRPC_PORT"`
	DBURL     string `mapstructure:"DB_URL"`
	JWTSecret string `mapstructure:"JWT_SECRET"`
}

func LoadConfig() (Config, error) {
	var c Config
	if err := readConfig(".env", &c, map[string]any{"APP_PORT": "8085", "GRPC_PORT": "50052"}); err != nil {
		return c, err
	}
	for k, v := range map[string]string{"APP_PORT": c.AppPort, "GRPC_PORT": c.GRPCPort} {
		if err := port(k, v); err != nil {
			return c, err
		}
	}
	if err := endpoint("DB_URL", c.DBURL, "postgres", "postgresql"); err != nil {
		return c, err
	}
	return c, jwtSecret(c.JWTSecret)
}
