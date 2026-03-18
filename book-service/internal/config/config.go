package config

import (
	"log"

	"github.com/spf13/viper"
)

type Config struct {
	App struct {
		Name string
		Env  string
	}
	Server struct {
		GRPCPort string `mapstructure:"grpc_port"`
	}
	Database struct {
		Host     string
		Port     int
		User     string
		Password string
		DBName   string `mapstructure:"dbname"`
		SSLMode  string `mapstructure:"sslmode"`
	}
}

func LoadConfig() *Config {
	viper.SetConfigName("config.dev")
	viper.SetConfigType("yaml")
	viper.AddConfigPath("./configs")

	err := viper.ReadInConfig()
	if err != nil {
		log.Fatal("Cannot read config:", err)
	}

	var cfg Config
	err = viper.Unmarshal(&cfg)
	if err != nil {
		log.Fatal("Cannot unmarshal config:", err)
	}

	return &cfg
}
