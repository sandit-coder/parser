package vo

import (
	"errors"

	"github.com/nyaruka/phonenumbers"
)

type PhoneNumber struct {
	value string
}

func NewPhoneNumber(value string) (PhoneNumber, error) {
	if value == "" {
		return PhoneNumber{}, errors.New("phone number is empty")
	}

	phoneNumber, err := phonenumbers.Parse(value, "")
	if err != nil {
		return PhoneNumber{}, errors.New("invalid phone number")
	}

	if !phonenumbers.IsValidNumber(phoneNumber) {
		return PhoneNumber{}, errors.New("invalid phone number")
	}

	normalized := phonenumbers.Format(phoneNumber, phonenumbers.E164)

	return PhoneNumber{normalized}, nil
}

func (e PhoneNumber) Value() string {
	return e.value
}
