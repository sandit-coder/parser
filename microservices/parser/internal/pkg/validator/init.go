package validator

import "github.com/go-playground/validator/v10"

func New() (*validator.Validate, error) {
	v := validator.New()

	return v, nil
}
