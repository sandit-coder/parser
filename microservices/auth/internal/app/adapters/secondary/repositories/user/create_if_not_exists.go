package user

import (
	"Hog-auth/internal/app/domain/entities"
	"context"
	"fmt"

	"github.com/google/uuid"
)

func (repo *Repository) CreateIfNotExists(ctx context.Context, user *entities.User) (uuid.UUID, error) {
	creds := user.Credentials()
	if len(creds) == 0 {
		return uuid.Nil, fmt.Errorf("user repository: user has no credentials")
	}
	cred := creds[0]

	const query = `
		WITH existing AS (
			SELECT user_id FROM user_credentials WHERE credential = $5
		),
		inserted_user AS (
			INSERT INTO users (id, user_type)
			SELECT $1, $2
			WHERE NOT EXISTS (SELECT 1 FROM existing)
			RETURNING id
		),
		inserted_cred AS (
			INSERT INTO user_credentials (id, user_id, credential_type, credential, created_at)
			SELECT $3, $1, $4, $5, $6
			WHERE NOT EXISTS (SELECT 1 FROM existing)
		)
		SELECT COALESCE(
			(SELECT id FROM inserted_user),
			(SELECT user_id FROM existing)
		)`

	var resultID uuid.UUID
	if err := repo.db.QueryRow(ctx, query,
		user.ID(), user.UserType().Value(),
		cred.ID(), cred.CredentialType().String(), cred.Credential(), cred.CreatedAt(),
	).Scan(&resultID); err != nil {
		return uuid.Nil, fmt.Errorf("user repository: create if not exists: %w", err)
	}

	return resultID, nil
}
