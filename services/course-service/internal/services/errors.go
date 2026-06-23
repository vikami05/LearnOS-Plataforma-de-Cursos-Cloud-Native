package services

import "errors"

var (
	ErrInvalidInput    = errors.New("invalid input")
	ErrCourseNotFound  = errors.New("course not found")
	ErrModuleNotFound  = errors.New("module not found")
	ErrLessonNotFound  = errors.New("lesson not found")
	ErrMaterialNotFound = errors.New("material not found")
	ErrForbidden       = errors.New("forbidden")
)
