package entities

import (
	"Hog-auth/internal/app/domain/types"
	"time"

	"github.com/google/uuid"
)

type UserCredential struct {
	id             uuid.UUID
	userID         uuid.UUID
	credentialType types.CredentialType
	credential     string
	createdAt      time.Time
}

func (u UserCredential) ID() uuid.UUID {
	return u.id
}
func (u UserCredential) UserId() uuid.UUID {
	return u.userID
}

func (u UserCredential) CredentialType() types.CredentialType {
	return u.credentialType
}

func (u UserCredential) Credential() string {
	return u.credential
}

func (u UserCredential) CreatedAt() time.Time {
	return u.createdAt
}

func NewUserCredential(id uuid.UUID, userID uuid.UUID, credentialType types.CredentialType, credential string, createdAt time.Time) (*UserCredential, error) {

	return &UserCredential{
		id:             id,
		userID:         userID,
		credential:     credential,
		credentialType: credentialType,
		createdAt:      createdAt,
	}, nil
}
