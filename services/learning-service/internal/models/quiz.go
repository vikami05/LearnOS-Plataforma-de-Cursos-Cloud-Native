package models

import "time"

type Quiz struct {
	ID              string    `json:"id"`
	CourseID        string    `json:"course_id"`
	ModuleID        *string   `json:"module_id"`
	Title           string    `json:"title"`
	Description     string    `json:"description"`
	PassingScore    int       `json:"passing_score"`
	AttemptsAllowed int       `json:"attempts_allowed"`
	IsActive        bool      `json:"is_active"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type CreateQuizRequest struct {
	Title           string `json:"title"`
	Description     string `json:"description"`
	PassingScore    int    `json:"passing_score"`
	AttemptsAllowed int    `json:"attempts_allowed"`
	ModuleID        string `json:"module_id"`
}

type UpdateQuizRequest struct {
	Title           string `json:"title"`
	Description     string `json:"description"`
	PassingScore    int    `json:"passing_score"`
	AttemptsAllowed int    `json:"attempts_allowed"`
	IsActive        bool   `json:"is_active"`
}

type QuizQuestion struct {
	ID           string    `json:"id"`
	QuizID       string    `json:"quiz_id"`
	Question     string    `json:"question"`
	QuestionType string    `json:"question_type"`
	Position     int       `json:"position"`
	Points       int       `json:"points"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type CreateQuestionRequest struct {
	Question     string `json:"question"`
	QuestionType string `json:"question_type"`
	Position     int    `json:"position"`
	Points       int    `json:"points"`
}

type QuizOption struct {
	ID         string    `json:"id"`
	QuestionID string    `json:"question_id"`
	OptionText string    `json:"option_text"`
	IsCorrect  bool      `json:"is_correct"`
	Position   int       `json:"position"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type CreateOptionRequest struct {
	OptionText string `json:"option_text"`
	IsCorrect  bool   `json:"is_correct"`
	Position   int    `json:"position"`
}

type QuizAttempt struct {
	ID            string     `json:"id"`
	UserID        string     `json:"user_id"`
	QuizID        string     `json:"quiz_id"`
	Score         float64    `json:"score"`
	Passed        bool       `json:"passed"`
	StartedAt     time.Time  `json:"started_at"`
	SubmittedAt   *time.Time `json:"submitted_at"`
	AttemptNumber int        `json:"attempt_number"`
}

type SubmitAttemptRequest struct {
	Answers map[string][]string `json:"answers"`
}
