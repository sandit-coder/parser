package auth

import (
	"Hog-auth/internal/app/domain/entities"
	"Hog-auth/internal/app/domain/types"
	"Hog-auth/internal/app/domain/vo"
	"context"
	"time"

	"github.com/google/uuid"
)

func (s *Service) getOrCreateUserByCredential(
	ctx context.Context,
	normalizedCredential string,
	credentialType types.CredentialType,
	userType vo.UserType,
) (uuid.UUID, error) {
	newID := uuid.New()

	cred, err := entities.NewUserCredential(uuid.New(), newID, credentialType, normalizedCredential, time.Now())
	if err != nil {
		return uuid.Nil, err
	}

	user, err := entities.NewUser(newID, userType, cred)
	if err != nil {
		return uuid.Nil, err
	}

	return s.userRepo.CreateIfNotExists(ctx, user)
}
