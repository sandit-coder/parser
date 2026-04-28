package jwt

import (
	"Hog-auth/internal/app/application/ports/services"
	"crypto/rsa"
)

type Config struct {
	PrivateKey string `koanf:"private_key"`
}

type Jwt struct {
	privateKey *rsa.PrivateKey
}

func New(cfg Config) (services.Jwt, error) {
	privateKey, err := ParsePrivateKeyFromPEM(cfg.PrivateKey)
	if err != nil {
		return nil, err
	}

	return &Jwt{privateKey: privateKey}, nil
}
