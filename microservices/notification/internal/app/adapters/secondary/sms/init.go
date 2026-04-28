package sms

import (
	"log/slog"
	"net/http"
	"notification/internal/app/application/ports"
)

type Config struct {
	ApiKey string `koanf:"api_key"`
	From   string `koanf:"from"`
}

type SMS struct {
	Config     Config
	logger     *slog.Logger
	httpClient *http.Client
}

func New(config Config, logger *slog.Logger) ports.SMS {
	return &SMS{
		Config:     config,
		logger:     logger,
		httpClient: &http.Client{},
	}
}
