package config

import (
	"log"

	"github.com/spf13/viper"
)

type Config struct {
	AppPort     string `mapstructure:"APP_PORT"`
	RabbitMQURL string `mapstructure:"RABBITMQ_URL"`
}

func LoadConfig() Config {
	viper.SetConfigFile(".env")
	viper.SetConfigType("env")
	viper.AutomaticEnv()

	viper.SetDefault("APP_PORT", "8083")
	viper.SetDefault("RABBITMQ_URL", "amqp://guest:replace_me@localhost:5672/")

	if err := viper.ReadInConfig(); err != nil {
		log.Printf("config file not found, using environment variables: %v", err)
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		log.Fatal(err)
	}

	return cfg
}
