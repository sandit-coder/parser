package auth

import (
	"Hog-auth/internal/app/adapters/secondary/jwt"
	"Hog-auth/internal/app/application/dto"
	"Hog-auth/internal/app/domain/entities"
	"Hog-auth/internal/app/domain/types"
	"Hog-auth/internal/app/domain/vo"
	"context"

	"github.com/google/uuid"
)

func (s *Service) OauthCallback(ctx context.Context, oauthCallback *dto.OauthCallback) (*dto.Tokens, error) {
	voEmail, err := vo.NewEmail(oauthCallback.Email)
	if err != nil {
		return nil, err
	}

	userType, err := vo.NewUserType(vo.Employer)
	if err != nil {
		return nil, err
	}

	userId, err := s.getOrCreateUserByCredential(ctx, voEmail.Value(), types.EmailCredentialType, userType)
	if err != nil {
		return nil, err
	}

	err = s.redis.Del(ctx, voEmail.Value()).Err()
	if err != nil {
		return nil, err
	}

	tokens, err := s.jwt.GenerateAuthTokens(userId, userType)
	if err != nil {
		return nil, err
	}

	refreshTokenHash, err := vo.NewRefreshTokenHash(tokens.RefreshToken)
	if err != nil {
		return nil, err
	}

	refreshSession, err := entities.NewRefreshSession(uuid.New(), userId, refreshTokenHash, userType)
	if err != nil {
		return nil, err
	}

	err = s.tx.Do(ctx, func(ctx context.Context) error {
		err := s.refreshSessionRepo.Create(ctx, refreshSession)
		if err != nil {
			return err
		}

		return nil
	})
	if err := s.redis.HMSet(ctx, tokens.RefreshToken,
		UserId, userId.String(),
		UserType, userType.Value,
		Active, Active).Err(); err != nil {
		return nil, err
	}
	if err := s.redis.Expire(ctx, tokens.RefreshToken, jwt.ExpireRefreshToken).Err(); err != nil {
		return nil, err
	}

	return tokens, nil

}
