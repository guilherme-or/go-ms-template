package user

import "errors"

var (
	ErrNotFound   = errors.New("user not found")
	ErrInvalid    = errors.New("invalid user")
	ErrEmailInUse = errors.New("email already in use")
	ErrPhoneInUse = errors.New("phone already in use")
	ErrNone       = errors.New("unable to find users")
)
