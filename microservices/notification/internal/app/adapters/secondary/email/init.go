package email

import (
	"log/slog"
	"notification/internal/app/application/ports"

	"gopkg.in/gomail.v2"
)

type Config struct {
	Host      string `koanf:"host"`
	Port      int    `koanf:"port"`
	Password  string `koanf:"password"`
	Username  string `koanf:"username"`
	FromEmail string `koanf:"from_email"`
}

type Email struct {
	config Config
	dialer *gomail.Dialer
	logger *slog.Logger
}

func New(logger *slog.Logger, config Config) ports.Email {

	return &Email{logger: logger,
		config: config,
		dialer: gomail.NewDialer(config.Host, config.Port, config.Username, config.Password)}
}
