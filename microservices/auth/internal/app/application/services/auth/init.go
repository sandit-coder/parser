package auth

import (
	"Hog-auth/internal/app/application/ports/publisher"
	"Hog-auth/internal/app/application/ports/repostiries"
	"Hog-auth/internal/app/application/ports/services"
	"Hog-auth/internal/app/application/services/auth/strategies"
	"Hog-auth/internal/app/domain/types"
	"log/slog"

	"github.com/avito-tech/go-transaction-manager/trm/v2"
	"github.com/redis/go-redis/v9"
)

type Service struct {
	tx                 trm.Manager
	logger             *slog.Logger
	userRepo           repostiries.User
	refreshSessionRepo repostiries.RefreshSession
	redis              *redis.Client
	jwt                services.Jwt
	publisher          publisher.Publisher

	strategies map[types.CredentialType]strategies.Strategy
}

func New(
	trm trm.Manager,
	logger *slog.Logger,
	userRepo repostiries.User,
	refreshSessionRepo repostiries.RefreshSession,
	jwt services.Jwt,
	redis *redis.Client,
	publisher publisher.Publisher) services.Auth {

	authStrategies := map[types.CredentialType]strategies.Strategy{
		types.PhoneCredentialType: strategies.NewPhoneNumberNormalizer(),
		types.EmailCredentialType: strategies.NewEmailNormalizer(),
	}

	return &Service{
		tx:                 trm,
		logger:             logger,
		userRepo:           userRepo,
		refreshSessionRepo: refreshSessionRepo,
		redis:              redis,
		jwt:                jwt,
		publisher:          publisher,
		strategies:         authStrategies,
	}
}
