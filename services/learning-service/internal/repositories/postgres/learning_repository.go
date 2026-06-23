package postgres

import (
	"context"
	"fmt"

	"learning-service/internal/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type LearningRepository struct {
	pool *pgxpool.Pool
}

func NewLearningRepository(pool *pgxpool.Pool) *LearningRepository {
	return &LearningRepository{pool: pool}
}

func (r *LearningRepository) GetProgress(ctx context.Context, userID, courseID string) (models.StudentProgress, error) {
	query := `
SELECT id::text, user_id, course_id::text, current_module_id::text, current_lesson_id::text,
       progress_percent, is_completed, completed_at, created_at, updated_at
FROM student_progress
WHERE user_id = $1 AND course_id = $2`

	var p models.StudentProgress
	err := r.pool.QueryRow(ctx, query, userID, courseID).Scan(
		&p.ID, &p.UserID, &p.CourseID, &p.CurrentModuleID, &p.CurrentLessonID,
		&p.ProgressPercent, &p.IsCompleted, &p.CompletedAt, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return models.StudentProgress{}, pgx.ErrNoRows
		}
		return models.StudentProgress{}, fmt.Errorf("get progress: %w", err)
	}
	return p, nil
}

func (r *LearningRepository) UpsertProgress(ctx context.Context, p models.StudentProgress) (models.StudentProgress, error) {
	query := `
INSERT INTO student_progress (user_id, course_id, current_module_id, current_lesson_id, progress_percent, is_completed, completed_at)
VALUES ($1, $2, $3, $4, $5, $6, $7)
ON CONFLICT (user_id, course_id)
DO UPDATE SET current_module_id = EXCLUDED.current_module_id,
             current_lesson_id = EXCLUDED.current_lesson_id,
             progress_percent = EXCLUDED.progress_percent,
             is_completed = EXCLUDED.is_completed,
             completed_at = EXCLUDED.completed_at,
             updated_at = NOW()
RETURNING id::text, user_id, course_id::text, current_module_id::text, current_lesson_id::text,
          progress_percent, is_completed, completed_at, created_at, updated_at`

	var result models.StudentProgress
	err := r.pool.QueryRow(ctx, query,
		p.UserID, p.CourseID, p.CurrentModuleID, p.CurrentLessonID,
		p.ProgressPercent, p.IsCompleted, p.CompletedAt,
	).Scan(
		&result.ID, &result.UserID, &result.CourseID, &result.CurrentModuleID, &result.CurrentLessonID,
		&result.ProgressPercent, &result.IsCompleted, &result.CompletedAt, &result.CreatedAt, &result.UpdatedAt,
	)
	if err != nil {
		return models.StudentProgress{}, fmt.Errorf("upsert progress: %w", err)
	}
	return result, nil
}

func (r *LearningRepository) CompleteLesson(ctx context.Context, userID, courseID, lessonID string) error {
	query := `
INSERT INTO lesson_completions (user_id, course_id, lesson_id)
VALUES ($1, $2, $3)
ON CONFLICT (user_id, course_id, lesson_id) DO NOTHING`
	_, err := r.pool.Exec(ctx, query, userID, courseID, lessonID)
	if err != nil {
		return fmt.Errorf("complete lesson: %w", err)
	}
	return nil
}

func (r *LearningRepository) ListCompletions(ctx context.Context, userID, courseID string) ([]models.LessonCompletion, error) {
	query := `
SELECT lc.id::text, lc.user_id, lc.lesson_id::text, lc.completed_at
FROM lesson_completions lc
WHERE lc.user_id = $1 AND lc.course_id = $2
ORDER BY lc.completed_at DESC`

	rows, err := r.pool.Query(ctx, query, userID, courseID)
	if err != nil {
		return nil, fmt.Errorf("list completions: %w", err)
	}
	defer rows.Close()

	completions := make([]models.LessonCompletion, 0)
	for rows.Next() {
		var lc models.LessonCompletion
		if err := rows.Scan(&lc.ID, &lc.UserID, &lc.LessonID, &lc.CompletedAt); err != nil {
			return nil, fmt.Errorf("scan completion: %w", err)
		}
		completions = append(completions, lc)
	}
	return completions, rows.Err()
}

func (r *LearningRepository) CountCompletionsByCourse(ctx context.Context, userID, courseID string) (int, error) {
	query := `SELECT COUNT(*) FROM lesson_completions WHERE user_id = $1 AND course_id = $2`
	var count int
	err := r.pool.QueryRow(ctx, query, userID, courseID).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("count completions by course: %w", err)
	}
	return count, nil
}

func (r *LearningRepository) GetCompletion(ctx context.Context, userID, lessonID string) (models.LessonCompletion, error) {
	query := `
SELECT id::text, user_id, lesson_id::text, completed_at
FROM lesson_completions
WHERE user_id = $1 AND lesson_id = $2`

	var lc models.LessonCompletion
	err := r.pool.QueryRow(ctx, query, userID, lessonID).Scan(&lc.ID, &lc.UserID, &lc.LessonID, &lc.CompletedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return models.LessonCompletion{}, pgx.ErrNoRows
		}
		return models.LessonCompletion{}, fmt.Errorf("get completion: %w", err)
	}
	return lc, nil
}

func (r *LearningRepository) ListQuizzes(ctx context.Context, courseID string) ([]models.Quiz, error) {
	query := `
SELECT id::text, course_id::text, module_id::text, title, description,
       passing_score, attempts_allowed, is_active, created_at, updated_at
FROM quizzes
WHERE course_id = $1
ORDER BY created_at DESC`

	rows, err := r.pool.Query(ctx, query, courseID)
	if err != nil {
		return nil, fmt.Errorf("list quizzes: %w", err)
	}
	defer rows.Close()

	quizzes := make([]models.Quiz, 0)
	for rows.Next() {
		var q models.Quiz
		if err := rows.Scan(&q.ID, &q.CourseID, &q.ModuleID, &q.Title, &q.Description,
			&q.PassingScore, &q.AttemptsAllowed, &q.IsActive, &q.CreatedAt, &q.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan quiz: %w", err)
		}
		quizzes = append(quizzes, q)
	}
	return quizzes, rows.Err()
}

func (r *LearningRepository) GetQuizByID(ctx context.Context, id string) (models.Quiz, error) {
	query := `
SELECT id::text, course_id::text, module_id::text, title, description,
       passing_score, attempts_allowed, is_active, created_at, updated_at
FROM quizzes
WHERE id = $1`

	var q models.Quiz
	err := r.pool.QueryRow(ctx, query, id).Scan(&q.ID, &q.CourseID, &q.ModuleID, &q.Title, &q.Description,
		&q.PassingScore, &q.AttemptsAllowed, &q.IsActive, &q.CreatedAt, &q.UpdatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return models.Quiz{}, pgx.ErrNoRows
		}
		return models.Quiz{}, fmt.Errorf("get quiz: %w", err)
	}
	return q, nil
}

func (r *LearningRepository) CreateQuiz(ctx context.Context, quiz models.Quiz) (models.Quiz, error) {
	query := `
INSERT INTO quizzes (course_id, module_id, title, description, passing_score, attempts_allowed, is_active)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING id::text, course_id::text, module_id::text, title, description,
          passing_score, attempts_allowed, is_active, created_at, updated_at`

	var created models.Quiz
	err := r.pool.QueryRow(ctx, query,
		quiz.CourseID, quiz.ModuleID, quiz.Title, quiz.Description,
		quiz.PassingScore, quiz.AttemptsAllowed, quiz.IsActive,
	).Scan(&created.ID, &created.CourseID, &created.ModuleID, &created.Title, &created.Description,
		&created.PassingScore, &created.AttemptsAllowed, &created.IsActive, &created.CreatedAt, &created.UpdatedAt)
	if err != nil {
		return models.Quiz{}, fmt.Errorf("create quiz: %w", err)
	}
	return created, nil
}

func (r *LearningRepository) UpdateQuiz(ctx context.Context, quiz models.Quiz) (models.Quiz, error) {
	query := `
UPDATE quizzes
SET title = $1, description = $2, passing_score = $3, attempts_allowed = $4,
    is_active = $5, updated_at = NOW()
WHERE id = $6
RETURNING id::text, course_id::text, module_id::text, title, description,
          passing_score, attempts_allowed, is_active, created_at, updated_at`

	var updated models.Quiz
	err := r.pool.QueryRow(ctx, query,
		quiz.Title, quiz.Description, quiz.PassingScore, quiz.AttemptsAllowed,
		quiz.IsActive, quiz.ID,
	).Scan(&updated.ID, &updated.CourseID, &updated.ModuleID, &updated.Title, &updated.Description,
		&updated.PassingScore, &updated.AttemptsAllowed, &updated.IsActive, &updated.CreatedAt, &updated.UpdatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return models.Quiz{}, pgx.ErrNoRows
		}
		return models.Quiz{}, fmt.Errorf("update quiz: %w", err)
	}
	return updated, nil
}

func (r *LearningRepository) DeleteQuiz(ctx context.Context, id string) error {
	cmd, err := r.pool.Exec(ctx, `DELETE FROM quizzes WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete quiz: %w", err)
	}
	if cmd.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

func (r *LearningRepository) ListQuestions(ctx context.Context, quizID string) ([]models.QuizQuestion, error) {
	query := `
SELECT id::text, quiz_id::text, question, question_type, position, points, created_at, updated_at
FROM quiz_questions
WHERE quiz_id = $1
ORDER BY position ASC`

	rows, err := r.pool.Query(ctx, query, quizID)
	if err != nil {
		return nil, fmt.Errorf("list questions: %w", err)
	}
	defer rows.Close()

	questions := make([]models.QuizQuestion, 0)
	for rows.Next() {
		var q models.QuizQuestion
		if err := rows.Scan(&q.ID, &q.QuizID, &q.Question, &q.QuestionType, &q.Position, &q.Points, &q.CreatedAt, &q.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan question: %w", err)
		}
		questions = append(questions, q)
	}
	return questions, rows.Err()
}

func (r *LearningRepository) CreateQuestion(ctx context.Context, question models.QuizQuestion) (models.QuizQuestion, error) {
	query := `
INSERT INTO quiz_questions (quiz_id, question, question_type, position, points)
VALUES ($1, $2, $3, $4, $5)
RETURNING id::text, quiz_id::text, question, question_type, position, points, created_at, updated_at`

	var created models.QuizQuestion
	err := r.pool.QueryRow(ctx, query,
		question.QuizID, question.Question, question.QuestionType, question.Position, question.Points,
	).Scan(&created.ID, &created.QuizID, &created.Question, &created.QuestionType, &created.Position, &created.Points, &created.CreatedAt, &created.UpdatedAt)
	if err != nil {
		return models.QuizQuestion{}, fmt.Errorf("create question: %w", err)
	}
	return created, nil
}

func (r *LearningRepository) DeleteQuestion(ctx context.Context, id string) error {
	cmd, err := r.pool.Exec(ctx, `DELETE FROM quiz_questions WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete question: %w", err)
	}
	if cmd.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

func (r *LearningRepository) ListOptions(ctx context.Context, questionID string) ([]models.QuizOption, error) {
	query := `
SELECT id::text, question_id::text, option_text, is_correct, position, created_at, updated_at
FROM quiz_options
WHERE question_id = $1
ORDER BY position ASC`

	rows, err := r.pool.Query(ctx, query, questionID)
	if err != nil {
		return nil, fmt.Errorf("list options: %w", err)
	}
	defer rows.Close()

	options := make([]models.QuizOption, 0)
	for rows.Next() {
		var o models.QuizOption
		if err := rows.Scan(&o.ID, &o.QuestionID, &o.OptionText, &o.IsCorrect, &o.Position, &o.CreatedAt, &o.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan option: %w", err)
		}
		options = append(options, o)
	}
	return options, rows.Err()
}

func (r *LearningRepository) CreateOption(ctx context.Context, option models.QuizOption) (models.QuizOption, error) {
	query := `
INSERT INTO quiz_options (question_id, option_text, is_correct, position)
VALUES ($1, $2, $3, $4)
RETURNING id::text, question_id::text, option_text, is_correct, position, created_at, updated_at`

	var created models.QuizOption
	err := r.pool.QueryRow(ctx, query, option.QuestionID, option.OptionText, option.IsCorrect, option.Position).Scan(
		&created.ID, &created.QuestionID, &created.OptionText, &created.IsCorrect, &created.Position, &created.CreatedAt, &created.UpdatedAt,
	)
	if err != nil {
		return models.QuizOption{}, fmt.Errorf("create option: %w", err)
	}
	return created, nil
}

func (r *LearningRepository) DeleteOptionsByQuestion(ctx context.Context, questionID string) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM quiz_options WHERE question_id = $1`, questionID)
	if err != nil {
		return fmt.Errorf("delete options: %w", err)
	}
	return nil
}

func (r *LearningRepository) CreateAttempt(ctx context.Context, attempt models.QuizAttempt) (models.QuizAttempt, error) {
	query := `
INSERT INTO quiz_attempts (user_id, quiz_id, score, passed, started_at, submitted_at, attempt_number)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING id::text, user_id, quiz_id::text, score, passed, started_at, submitted_at, attempt_number`

	var created models.QuizAttempt
	err := r.pool.QueryRow(ctx, query,
		attempt.UserID, attempt.QuizID, attempt.Score, attempt.Passed,
		attempt.StartedAt, attempt.SubmittedAt, attempt.AttemptNumber,
	).Scan(&created.ID, &created.UserID, &created.QuizID, &created.Score,
		&created.Passed, &created.StartedAt, &created.SubmittedAt, &created.AttemptNumber)
	if err != nil {
		return models.QuizAttempt{}, fmt.Errorf("create attempt: %w", err)
	}
	return created, nil
}

func (r *LearningRepository) ListAttempts(ctx context.Context, quizID, userID string) ([]models.QuizAttempt, error) {
	query := `
SELECT id::text, user_id, quiz_id::text, score, passed, started_at, submitted_at, attempt_number
FROM quiz_attempts
WHERE quiz_id = $1 AND user_id = $2
ORDER BY attempt_number ASC`

	rows, err := r.pool.Query(ctx, query, quizID, userID)
	if err != nil {
		return nil, fmt.Errorf("list attempts: %w", err)
	}
	defer rows.Close()

	attempts := make([]models.QuizAttempt, 0)
	for rows.Next() {
		var a models.QuizAttempt
		if err := rows.Scan(&a.ID, &a.UserID, &a.QuizID, &a.Score, &a.Passed, &a.StartedAt, &a.SubmittedAt, &a.AttemptNumber); err != nil {
			return nil, fmt.Errorf("scan attempt: %w", err)
		}
		attempts = append(attempts, a)
	}
	return attempts, rows.Err()
}

func (r *LearningRepository) ListAllProgress(ctx context.Context, courseID string) ([]models.CourseStudentProgress, error) {
	query := `
SELECT sp.user_id, sp.progress_percent, sp.is_completed, sp.completed_at, sp.updated_at,
       (SELECT COUNT(*) FROM lesson_completions lc WHERE lc.user_id = sp.user_id AND lc.course_id = sp.course_id) AS completed_lessons
FROM student_progress sp
WHERE sp.course_id = $1
ORDER BY sp.updated_at DESC`

	rows, err := r.pool.Query(ctx, query, courseID)
	if err != nil {
		return nil, fmt.Errorf("list all progress: %w", err)
	}
	defer rows.Close()

	items := make([]models.CourseStudentProgress, 0)
	for rows.Next() {
		var item models.CourseStudentProgress
		if err := rows.Scan(&item.UserID, &item.ProgressPercent, &item.IsCompleted, &item.CompletedAt, &item.LastActivity, &item.CompletedLessons); err != nil {
			return nil, fmt.Errorf("scan student progress: %w", err)
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *LearningRepository) GetAttemptsCount(ctx context.Context, quizID, userID string) (int, error) {
	query := `SELECT COUNT(*) FROM quiz_attempts WHERE quiz_id = $1 AND user_id = $2`
	var count int
	err := r.pool.QueryRow(ctx, query, quizID, userID).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("count attempts: %w", err)
	}
	return count, nil
}

func (r *LearningRepository) CreateCertificate(ctx context.Context, cert models.Certificate) (models.Certificate, error) {
	query := `
INSERT INTO certificates (user_id, course_id, course_title, user_name, certificate_url, metadata)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (user_id, course_id)
DO UPDATE SET certificate_url = EXCLUDED.certificate_url, metadata = EXCLUDED.metadata, issued_at = NOW()
RETURNING id::text, user_id, course_id::text, course_title, user_name, issued_at, certificate_url, metadata`

	var created models.Certificate
	err := r.pool.QueryRow(ctx, query,
		cert.UserID, cert.CourseID, cert.CourseTitle, cert.UserName,
		cert.CertificateURL, cert.Metadata,
	).Scan(&created.ID, &created.UserID, &created.CourseID, &created.CourseTitle,
		&created.UserName, &created.IssuedAt, &created.CertificateURL, &created.Metadata)
	if err != nil {
		return models.Certificate{}, fmt.Errorf("create certificate: %w", err)
	}
	return created, nil
}

func (r *LearningRepository) ListCertificatesByUser(ctx context.Context, userID string) ([]models.Certificate, error) {
	query := `
SELECT id::text, user_id, course_id::text, course_title, user_name, issued_at, certificate_url, metadata
FROM certificates
WHERE user_id = $1
ORDER BY issued_at DESC`

	rows, err := r.pool.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("list certificates: %w", err)
	}
	defer rows.Close()

	certs := make([]models.Certificate, 0)
	for rows.Next() {
		var c models.Certificate
		if err := rows.Scan(&c.ID, &c.UserID, &c.CourseID, &c.CourseTitle,
			&c.UserName, &c.IssuedAt, &c.CertificateURL, &c.Metadata); err != nil {
			return nil, fmt.Errorf("scan certificate: %w", err)
		}
		certs = append(certs, c)
	}
	return certs, rows.Err()
}

func (r *LearningRepository) GetCertificate(ctx context.Context, id string) (models.Certificate, error) {
	query := `
SELECT id::text, user_id, course_id::text, course_title, user_name, issued_at, certificate_url, metadata
FROM certificates
WHERE id = $1`

	var c models.Certificate
	err := r.pool.QueryRow(ctx, query, id).Scan(&c.ID, &c.UserID, &c.CourseID, &c.CourseTitle,
		&c.UserName, &c.IssuedAt, &c.CertificateURL, &c.Metadata)
	if err != nil {
		if err == pgx.ErrNoRows {
			return models.Certificate{}, pgx.ErrNoRows
		}
		return models.Certificate{}, fmt.Errorf("get certificate: %w", err)
	}
	return c, nil
}

func (r *LearningRepository) GetCertificateByUserAndCourse(ctx context.Context, userID, courseID string) (models.Certificate, error) {
	query := `
SELECT id::text, user_id, course_id::text, course_title, user_name, issued_at, certificate_url, metadata
FROM certificates
WHERE user_id = $1 AND course_id = $2`

	var c models.Certificate
	err := r.pool.QueryRow(ctx, query, userID, courseID).Scan(&c.ID, &c.UserID, &c.CourseID, &c.CourseTitle,
		&c.UserName, &c.IssuedAt, &c.CertificateURL, &c.Metadata)
	if err != nil {
		if err == pgx.ErrNoRows {
			return models.Certificate{}, pgx.ErrNoRows
		}
		return models.Certificate{}, fmt.Errorf("get certificate by user and course: %w", err)
	}
	return c, nil
}
