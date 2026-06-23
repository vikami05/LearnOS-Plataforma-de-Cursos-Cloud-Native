package services

import "errors"

var (
	ErrInvalidInput      = errors.New("invalid input")
	ErrNotFound          = errors.New("not found")
	ErrForbidden         = errors.New("forbidden")
	ErrQuizNotFound      = errors.New("quiz not found")
	ErrProgressNotFound  = errors.New("progress not found")
	ErrAttemptsExhausted = errors.New("attempts exhausted")
	ErrAlreadyCompleted  = errors.New("lesson already completed")
)
