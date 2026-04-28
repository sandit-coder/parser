package auth

import (
	"Hog-auth/internal/app/domain/vo"
	"context"
	"fmt"

	"github.com/google/uuid"
)

func (s *Service) Refresh(ctx context.Context, refreshToken string) (string, error) {
	vals, err := s.redis.HGetAll(ctx, refreshToken).Result()
	if err != nil {
		return "", err
	}

	if len(vals) == 0 {
		return "", fmt.Errorf("session expired")
	}

	isActive := vals[Active]

	if isActive == Revoked {
		refreshHash, err := vo.NewRefreshTokenHash(refreshToken)
		if err != nil {
			return "", err
		}

		if err := s.refreshSessionRepo.RevokedByHash(ctx, refreshHash.Value()); err != nil {
			return "", err
		}

		return "", fmt.Errorf("session is revoked")
	}

	userId, err := uuid.Parse(vals[UserId])
	if err != nil {
		return "", err
	}

	userType := vals[UserType]

	if userType == "" {
		return "", fmt.Errorf("invalid user type")
	}

	voRole, err := vo.NewUserType(userType)
	if err != nil {
		return "", fmt.Errorf("invalid role")
	}

	accessToken, err := s.jwt.GenerateAccessToken(userId, voRole)
	if err != nil {
		return "", err
	}

	return accessToken, nil
}
