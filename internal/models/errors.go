package models

import "errors"

var (
	ErrorNoRecord = errors.New("models: not matching record found")

	ErrInvalidCredentials = errors.New("models: invalid credentials")

	ErrDuplicateEmail = errors.New("models: duplicated email")
)
