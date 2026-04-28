package types

import (
	"fmt"
	"strings"
)

type CredentialType int

const (
	EmailCredentialType CredentialType = iota
	PhoneCredentialType
)

func ToCredentialType(credentialType string) (CredentialType, error) {
	var credType CredentialType

	switch strings.ToLower(credentialType) {
	case "email":
		credType = EmailCredentialType
	case "phone":
		credType = PhoneCredentialType
	default:
		return credType, fmt.Errorf("invalid credential type")
	}

	return credType, nil
}

func (c CredentialType) String() string {
	var credType string

	switch c {
	case EmailCredentialType:
		credType = "email"
	case PhoneCredentialType:
		credType = "phone"
	}

	return credType
}
