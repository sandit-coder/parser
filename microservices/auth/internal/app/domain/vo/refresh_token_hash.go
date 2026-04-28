package vo

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
)

type RefreshTokenHash struct {
	value string
}

func NewRefreshTokenHash(value string) (RefreshTokenHash, error) {
	if value == "" {
		return RefreshTokenHash{}, errors.New("value is empty")
	}

	hash := sha256.Sum256([]byte(value))

	return RefreshTokenHash{
		hex.EncodeToString(hash[:]),
	}, nil
}

func (e RefreshTokenHash) Value() string {
	return e.value
}
