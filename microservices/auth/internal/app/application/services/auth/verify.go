package auth

import (
	"Hog-auth/internal/app/adapters/secondary/jwt"
	"Hog-auth/internal/app/application/dto"
	"Hog-auth/internal/app/domain/entities"
	"Hog-auth/internal/app/domain/types"
	"Hog-auth/internal/app/domain/vo"
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/pquerna/otp/totp"
)

func (s *Service) Verify(ctx context.Context, verificationDto *dto.Verify) (uuid.UUID, *dto.Tokens, error) {
	regType, err := types.ToCredentialType(verificationDto.Type)
	if err != nil {
		return uuid.Nil, nil, err
	}

	normalizer, ok := s.strategies[regType]
	if !ok {
		return uuid.Nil, nil, fmt.Errorf("unknown verification type")
	}

	userType, err := vo.NewUserType(verificationDto.Role)
	if err != nil {
		return uuid.Nil, nil, err
	}

	normalizeCredential, err := normalizer.NormalizeCredential(verificationDto.Credential)
	if err != nil {
		return uuid.Nil, nil, err
	}

	secret, err := s.redis.Get(ctx, normalizeCredential).Result()
	if err != nil {
		return uuid.Nil, nil, err
	}

	if !totp.Validate(verificationDto.Code, secret) {
		return uuid.Nil, nil, fmt.Errorf("invalid code")
	}

	if err := s.redis.Del(ctx, normalizeCredential).Err(); err != nil {
		return uuid.Nil, nil, err
	}

	var (
		userId uuid.UUID
		tokens *dto.Tokens
	)

	err = s.tx.Do(ctx, func(ctx context.Context) error {
		var txErr error

		userId, txErr = s.getOrCreateUserByCredential(ctx, normalizeCredential, regType, userType)
		if txErr != nil {
			return txErr
		}

		tokens, txErr = s.jwt.GenerateAuthTokens(userId, userType)
		if txErr != nil {
			return txErr
		}

		refreshTokenHash, txErr := vo.NewRefreshTokenHash(tokens.RefreshToken)
		if txErr != nil {
			return txErr
		}

		refreshSession, txErr := entities.NewRefreshSession(uuid.New(), userId, refreshTokenHash, userType)
		if txErr != nil {
			return txErr
		}

		return s.refreshSessionRepo.Create(ctx, refreshSession)
	})

	if err != nil {
		return uuid.Nil, nil, err
	}

	if err := s.redis.HMSet(ctx, tokens.RefreshToken,
		UserId, userId.String(),
		UserType, userType.Value,
		Active, Active).Err(); err != nil {
		return uuid.Nil, nil, err
	}
	if err := s.redis.Expire(ctx, tokens.RefreshToken, jwt.ExpireRefreshToken).Err(); err != nil {
		return uuid.Nil, nil, err
	}

	return userId, tokens, nil
}
