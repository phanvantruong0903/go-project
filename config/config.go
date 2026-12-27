package config

import (
	"fmt"

	"github.com/caarlos0/env/v11"
)

type (
	Config struct {
		App     app
		HTTP    http
		Log     log
		Pg      pg
		Swagger swagger
		Metrics metrics
		Tracing tracing
	}

	app struct {
		Name    string `env:"APP_NAME,required"`
		Version string `env:"APP_VERSION,required"`
	}

	http struct {
		Port string `env:"HTTP_PORT,required" envDefault:"8080"`
	}

	log struct {
		Level string `env:"LOG_LEVEL" envDefault:"info"`
	}

	pg struct {
		PoolMax int    `env:"PG_MAX_POOL_MAX" envDefault:"10"`
		URL     string `env:"PG_URL,required"`
	}

	swagger struct {
		Enabled bool `env:"SWAGGER_ENABLED" envDefault:"false"`
	}

	metrics struct {
		Enabled bool `env:"METRICS_ENABLED" envDefault:"false"`
	}

	tracing struct {
		Enabled bool `env:"TRACING_ENABLED" envDefault:"false"`
	}
)

func NewConfig() (*Config, error) {
	cfg := &Config{}
	if err := env.Parse(cfg); err != nil {
		return nil, fmt.Errorf("config error: %w", err)
	}

	return cfg, nil
}
