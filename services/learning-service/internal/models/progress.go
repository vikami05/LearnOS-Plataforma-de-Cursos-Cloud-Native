package models

import "time"

type StudentProgress struct {
	ID               string     `json:"id"`
	UserID           string     `json:"user_id"`
	CourseID         string     `json:"course_id"`
	CurrentModuleID  *string    `json:"current_module_id"`
	CurrentLessonID  *string    `json:"current_lesson_id"`
	ProgressPercent  float64    `json:"progress_percent"`
	IsCompleted      bool       `json:"is_completed"`
	CompletedAt      *time.Time `json:"completed_at"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

type LessonCompletion struct {
	ID          string    `json:"id"`
	UserID      string    `json:"user_id"`
	LessonID    string    `json:"lesson_id"`
	CompletedAt time.Time `json:"completed_at"`
}

type CourseStudentProgress struct {
	UserID           string     `json:"user_id"`
	ProgressPercent  float64    `json:"progress_percent"`
	IsCompleted      bool       `json:"is_completed"`
	CompletedAt      *time.Time `json:"completed_at"`
	LastActivity     time.Time  `json:"last_activity"`
	CompletedLessons int        `json:"completed_lessons"`
}
