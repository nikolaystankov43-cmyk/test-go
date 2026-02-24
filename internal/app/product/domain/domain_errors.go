package domain

import "errors"

var (
	ErrInvalidInput          = errors.New("invalid input")
	ErrInvalidPrice          = errors.New("price must be positive")
	ErrProductNotFound       = errors.New("product not found")
	ErrProductNotActive      = errors.New("product is not active")
	ErrProductArchived       = errors.New("product is archived")
	ErrInvalidDiscountPeriod = errors.New("discount period is invalid")
	ErrInvalidDiscountPercent = errors.New("discount percent must be between 0 and 100")
)
