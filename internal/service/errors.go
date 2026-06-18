package service

import "errors"

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrClientLocked       = errors.New("client temporarily locked")
	ErrInactiveMerchant   = errors.New("inactive merchant")
	ErrInvalidInput       = errors.New("invalid input")
	ErrDuplicate          = errors.New("duplicate")
	ErrNotFound           = errors.New("not found")
	ErrPreviousDay        = errors.New("transaction is not from current business day")
	ErrForbiddenMerchant  = errors.New("merchant is not allowed to access this resource")
)
