package vo

import (
	"fmt"
	"net/mail"
)

type Email struct {
	value string
}

func NewEmail(value string) (Email, error) {
	address, err := mail.ParseAddress(value)
	if err != nil {
		return Email{}, fmt.Errorf("invalid email: %w", err)
	}

	return Email{address.Address}, nil
}

func (e Email) Value() string {
	return e.value
}
