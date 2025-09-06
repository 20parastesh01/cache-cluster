package repositories

import "errors"

var (
	ErrKeyNotFound = errors.New("key not found")
	ErrUnknown     = errors.New("unknown error")
)
