package vo

import (
	"fmt"
	"strings"
)

const (
	Seeker   = "seeker"
	Employer = "employer"
)

type UserType struct {
	value string
}

func NewUserType(value string) (UserType, error) {
	if value == "" {
		return UserType{}, fmt.Errorf("value is empty")
	}

	switch strings.ToLower(value) {
	case Seeker:
		return UserType{Seeker}, nil
	case Employer:
		return UserType{Employer}, nil
	default:
		return UserType{}, fmt.Errorf("unknown role")
	}
}

func (e UserType) Value() string {
	return e.value
}
