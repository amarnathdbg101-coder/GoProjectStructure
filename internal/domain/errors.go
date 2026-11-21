// Package domain contains business errors shared across layers.
package domain

import "errors"

// Standard domain-level business errors.
var (
	// ErrUserNotFound indicates that no user matching the criteria was found.
	ErrUserNotFound = errors.New("user not found")

	// ErrEmailAlreadyExists indicates an attempt to register with an already registered email.
	ErrEmailAlreadyExists = errors.New("email is already registered")

	// ErrInvalidInput indicates bad request payload or missing required fields.
	ErrInvalidInput = errors.New("invalid request payload")

	// ErrInvalidCredentials indicates incorrect password or email during login.
	ErrInvalidCredentials = errors.New("invalid email or password")
)
