package dto

import (
	"github.com/google/uuid"
)

type User struct {
	Id          uuid.UUID `json:"id" validate:"required"`
	PhoneNumber string    `json:"phone_number" validate:"required, e164"`
	Email       string    `json:"email" validate:"required,email"`
}

// UserListItem — облегчённое представление пользователя для списочных ответов.
type UserListItem struct {
	ID             uuid.UUID `json:"id"`
	UserType       string    `json:"user_type"`
	Credential     string    `json:"credential"`
	CredentialType string    `json:"credential_type"`
}
