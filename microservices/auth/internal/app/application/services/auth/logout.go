package auth

import (
	"Hog-auth/internal/app/domain/vo"
	"context"
	"fmt"
)

func (s *Service) Logout(ctx context.Context, refreshToken string) error {
	if refreshToken == "" {
		return fmt.Errorf("session  is empty")
	}

	vals, err := s.redis.HGetAll(ctx, refreshToken).Result()
	if err != nil || vals == nil {
		return err
	}

	refreshHash, err := vo.NewRefreshTokenHash(refreshToken)
	if err != nil {
		return err
	}

	if err := s.tx.Do(ctx, func(ctx context.Context) error {
		if err = s.refreshSessionRepo.RevokedByHash(ctx, refreshHash.Value()); err != nil {
			return err
		}

		return nil

	}); err != nil {
		return err
	}

	err = s.redis.HMSet(ctx, refreshToken,
		Active, Revoked).Err()
	if err != nil {
		return fmt.Errorf("error with redis HMSet: %w", err)
	}

	return nil
}
