package config

import (
	"fmt"

	"github.com/go-playground/validator/v10"
	"github.com/spf13/viper"
)

type Config struct {
	Env         string `validate:"required,oneof=development staging production"`
	PostgresURL string `validate:"required,url"`
	Port        int    `validate:"required,min=1,max=65535"`
}

func Load() (*Config, error) {
	v := viper.New()
	v.AutomaticEnv()

	cfg := Config{
		Env:         v.GetString("APP_ENV"),
		PostgresURL: v.GetString("POSTGRES_URL"),
		Port:        v.GetInt("PORT"),
	}
	if err := validator.New().Struct(&cfg); err != nil {
		return nil, fmt.Errorf("validate config: %w", err)
	}
	return &cfg, nil
}
