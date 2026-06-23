package repositories

import (
	"context"

	"learning-service/internal/models"
)

type LearningRepository interface {
	GetProgress(ctx context.Context, userID, courseID string) (models.StudentProgress, error)
	UpsertProgress(ctx context.Context, progress models.StudentProgress) (models.StudentProgress, error)
	CompleteLesson(ctx context.Context, userID, courseID, lessonID string) error
	ListCompletions(ctx context.Context, userID, courseID string) ([]models.LessonCompletion, error)
	CountCompletionsByCourse(ctx context.Context, userID, courseID string) (int, error)
	GetCompletion(ctx context.Context, userID, lessonID string) (models.LessonCompletion, error)

	ListQuizzes(ctx context.Context, courseID string) ([]models.Quiz, error)
	GetQuizByID(ctx context.Context, id string) (models.Quiz, error)
	CreateQuiz(ctx context.Context, quiz models.Quiz) (models.Quiz, error)
	UpdateQuiz(ctx context.Context, quiz models.Quiz) (models.Quiz, error)
	DeleteQuiz(ctx context.Context, id string) error

	ListQuestions(ctx context.Context, quizID string) ([]models.QuizQuestion, error)
	CreateQuestion(ctx context.Context, question models.QuizQuestion) (models.QuizQuestion, error)
	DeleteQuestion(ctx context.Context, id string) error

	ListOptions(ctx context.Context, questionID string) ([]models.QuizOption, error)
	CreateOption(ctx context.Context, option models.QuizOption) (models.QuizOption, error)
	DeleteOptionsByQuestion(ctx context.Context, questionID string) error

	ListAllProgress(ctx context.Context, courseID string) ([]models.CourseStudentProgress, error)
	CreateAttempt(ctx context.Context, attempt models.QuizAttempt) (models.QuizAttempt, error)
	ListAttempts(ctx context.Context, quizID, userID string) ([]models.QuizAttempt, error)
	GetAttemptsCount(ctx context.Context, quizID, userID string) (int, error)

	CreateCertificate(ctx context.Context, cert models.Certificate) (models.Certificate, error)
	ListCertificatesByUser(ctx context.Context, userID string) ([]models.Certificate, error)
	GetCertificate(ctx context.Context, id string) (models.Certificate, error)
	GetCertificateByUserAndCourse(ctx context.Context, userID, courseID string) (models.Certificate, error)
}
