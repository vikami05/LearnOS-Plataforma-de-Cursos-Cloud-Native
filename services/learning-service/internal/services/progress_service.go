package services

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"learning-service/internal/certgen"
	"learning-service/internal/models"
	"learning-service/internal/repositories"

	"github.com/jackc/pgx/v5"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type LearningService interface {
	GetProgress(ctx context.Context, userID, courseID string) (models.StudentProgress, error)
	CompleteLesson(ctx context.Context, userID, courseID, lessonID string) (models.StudentProgress, error)
	ListCompletions(ctx context.Context, userID, courseID string) ([]models.LessonCompletion, error)
	ListAllProgress(ctx context.Context, role, courseID string) ([]models.CourseStudentProgress, error)

	ListQuizzes(ctx context.Context, courseID string) ([]models.Quiz, error)
	GetQuizByID(ctx context.Context, id string) (models.Quiz, error)
	CreateQuiz(ctx context.Context, userID, role, courseID string, req models.CreateQuizRequest) (models.Quiz, error)
	UpdateQuiz(ctx context.Context, userID, role, id string, req models.UpdateQuizRequest) (models.Quiz, error)
	DeleteQuiz(ctx context.Context, userID, role, id string) error

	SubmitAttempt(ctx context.Context, userID, quizID string, req models.SubmitAttemptRequest) (models.QuizAttempt, error)
	ListAttempts(ctx context.Context, userID, quizID string) ([]models.QuizAttempt, error)

	ListQuestions(ctx context.Context, quizID string) ([]models.QuizQuestion, error)
	CreateQuestion(ctx context.Context, userID, role, quizID string, req models.CreateQuestionRequest) (models.QuizQuestion, error)
	DeleteQuestion(ctx context.Context, userID, role, questionID string) error

	IssueCertificate(ctx context.Context, userID, courseID, firstName, lastName string) (models.Certificate, error)
	ListMyCertificates(ctx context.Context, userID string) ([]models.Certificate, error)
	GetCertificate(ctx context.Context, userID, certificateID string) (models.Certificate, error)
	DownloadCertificate(ctx context.Context, userID, courseID string) ([]byte, string, error)
	ListOptions(ctx context.Context, questionID string) ([]models.QuizOption, error)
	CreateOption(ctx context.Context, userID, role, questionID string, req models.CreateOptionRequest) (models.QuizOption, error)
}

type learningService struct {
	repo             repositories.LearningRepository
	logger           *slog.Logger
	courseServiceURL string
	ollamaURL        string
	httpClient       *http.Client
	minioClient      *minio.Client
	minioBucket      string
}

func NewLearningService(repo repositories.LearningRepository, logger *slog.Logger, courseServiceURL, minioEndpoint, minioAccessKey, minioSecretKey, minioBucket, ollamaURL string) LearningService {
	mc, err := minio.New(minioEndpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(minioAccessKey, minioSecretKey, ""),
		Secure: false,
	})
	if err != nil && logger != nil {
		logger.Warn("minio client init failed, certificates will not be uploaded", "error", err)
	}
	if mc != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := mc.MakeBucket(ctx, minioBucket, minio.MakeBucketOptions{}); err != nil {
			exists, checkErr := mc.BucketExists(ctx, minioBucket)
			if checkErr != nil || !exists {
				if logger != nil {
					logger.Warn("minio bucket ensure failed", "error", err)
				}
			}
		}
	}
	return &learningService{
		repo:             repo,
		logger:           logger,
		courseServiceURL: courseServiceURL,
		ollamaURL:        ollamaURL,
		httpClient:       &http.Client{Timeout: 10 * time.Second},
		minioClient:      mc,
		minioBucket:      minioBucket,
	}
}

func (s *learningService) GetProgress(ctx context.Context, userID, courseID string) (models.StudentProgress, error) {
	if strings.TrimSpace(userID) == "" || strings.TrimSpace(courseID) == "" {
		return models.StudentProgress{}, ErrInvalidInput
	}
	progress, err := s.repo.GetProgress(ctx, userID, courseID)
	if err != nil {
		if err == pgx.ErrNoRows {
			return models.StudentProgress{}, ErrProgressNotFound
		}
		return models.StudentProgress{}, fmt.Errorf("get progress: %w", err)
	}
	return progress, nil
}

func (s *learningService) CompleteLesson(ctx context.Context, userID, courseID, lessonID string) (models.StudentProgress, error) {
	if strings.TrimSpace(userID) == "" || strings.TrimSpace(courseID) == "" || strings.TrimSpace(lessonID) == "" {
		return models.StudentProgress{}, ErrInvalidInput
	}

	if err := s.repo.CompleteLesson(ctx, userID, courseID, lessonID); err != nil {
		return models.StudentProgress{}, fmt.Errorf("complete lesson: %w", err)
	}

	totalLessons, err := s.fetchTotalLessons(ctx, courseID)
	if err != nil {
		return models.StudentProgress{}, fmt.Errorf("fetch total lessons: %w", err)
	}

	completedCount, err := s.repo.CountCompletionsByCourse(ctx, userID, courseID)
	if err != nil {
		return models.StudentProgress{}, fmt.Errorf("count completions: %w", err)
	}

	now := time.Now().UTC()
	progressPercent := 0.0
	isCompleted := false
	var completedAt *time.Time

	if totalLessons > 0 {
		progressPercent = float64(completedCount) / float64(totalLessons) * 100
		isCompleted = completedCount >= totalLessons
		if isCompleted {
			completedAt = &now
		}
	}

	result, err := s.repo.UpsertProgress(ctx, models.StudentProgress{
		UserID:          userID,
		CourseID:        courseID,
		CurrentLessonID: &lessonID,
		ProgressPercent: progressPercent,
		IsCompleted:     isCompleted,
		CompletedAt:     completedAt,
	})
	if err != nil {
		return models.StudentProgress{}, fmt.Errorf("upsert progress after complete: %w", err)
	}

	if s.logger != nil {
		s.logger.Info("lesson_completed",
			"lesson_id", lessonID, "course_id", courseID, "user_id", userID,
			"progress", progressPercent, "completed", isCompleted)
	}

	return result, nil
}

func (s *learningService) IssueCertificate(ctx context.Context, userID, courseID, firstName, lastName string) (models.Certificate, error) {
	if strings.TrimSpace(userID) == "" || strings.TrimSpace(courseID) == "" {
		return models.Certificate{}, ErrInvalidInput
	}

	progress, err := s.repo.GetProgress(ctx, userID, courseID)
	if err != nil {
		if err == pgx.ErrNoRows {
			return models.Certificate{}, ErrProgressNotFound
		}
		return models.Certificate{}, fmt.Errorf("get progress for certificate: %w", err)
	}
	if !progress.IsCompleted {
		return models.Certificate{}, ErrInvalidInput
	}

	courseTitle, err := s.fetchCourseTitle(ctx, courseID)
	if err != nil {
		return models.Certificate{}, fmt.Errorf("fetch course title: %w", err)
	}

	userName := strings.TrimSpace(fmt.Sprintf("%s %s", firstName, lastName))
	if userName == "" {
		userName = userID
	}
	certID := fmt.Sprintf("%s-%s", userID, courseID)

	completedAt := time.Now().UTC()
	if progress.CompletedAt != nil {
		completedAt = *progress.CompletedAt
	}

	message := s.fetchOllamaMessage(ctx, userName, courseTitle)

	pdfData, err := certgen.Generate(certgen.CertData{
		StudentName: userName,
		CourseTitle: courseTitle,
		CompletedAt: completedAt,
		CertID:      certID,
		IssuedAt:    time.Now().UTC(),
		Message:     message,
	})
	if err != nil {
		return models.Certificate{}, fmt.Errorf("generate pdf: %w", err)
	}

	certURL := ""
	if s.minioClient != nil {
		objectName := fmt.Sprintf("certificates/%s/%s.pdf", userID, courseID)
		_, err := s.minioClient.PutObject(ctx, s.minioBucket, objectName,
			bytes.NewReader(pdfData), int64(len(pdfData)),
			minio.PutObjectOptions{ContentType: "application/pdf"},
		)
		if err != nil {
			return models.Certificate{}, fmt.Errorf("upload pdf to minio: %w", err)
		}
		certURL = fmt.Sprintf("/api/v1/certificates/%s/%s/download", userID, courseID)
	}

	cert, err := s.repo.CreateCertificate(ctx, models.Certificate{
		UserID:         userID,
		CourseID:       courseID,
		CourseTitle:    courseTitle,
		UserName:       userName,
		CertificateURL: certURL,
	})
	if err != nil {
		return models.Certificate{}, fmt.Errorf("create certificate: %w", err)
	}

	if s.logger != nil {
		s.logger.Info("certificate_issued", "cert_id", cert.ID, "user_id", userID, "course_id", courseID)
	}
	return cert, nil
}

func (s *learningService) DownloadCertificate(ctx context.Context, userID, courseID string) ([]byte, string, error) {
	if strings.TrimSpace(userID) == "" || strings.TrimSpace(courseID) == "" {
		return nil, "", ErrInvalidInput
	}
	objectName := fmt.Sprintf("certificates/%s/%s.pdf", userID, courseID)
	obj, err := s.minioClient.GetObject(ctx, s.minioBucket, objectName, minio.GetObjectOptions{})
	if err != nil {
		return nil, "", fmt.Errorf("get certificate from minio: %w", err)
	}
	defer obj.Close()

	data, err := io.ReadAll(obj)
	if err != nil {
		return nil, "", fmt.Errorf("read certificate from minio: %w", err)
	}
	filename := fmt.Sprintf("certificate_%s.pdf", courseID)
	return data, filename, nil
}

func (s *learningService) ListMyCertificates(ctx context.Context, userID string) ([]models.Certificate, error) {
	if strings.TrimSpace(userID) == "" {
		return nil, ErrInvalidInput
	}
	return s.repo.ListCertificatesByUser(ctx, userID)
}

func (s *learningService) GetCertificate(ctx context.Context, userID, certificateID string) (models.Certificate, error) {
	if strings.TrimSpace(userID) == "" || strings.TrimSpace(certificateID) == "" {
		return models.Certificate{}, ErrInvalidInput
	}
	cert, err := s.repo.GetCertificate(ctx, certificateID)
	if err != nil {
		if err == pgx.ErrNoRows {
			return models.Certificate{}, ErrNotFound
		}
		return models.Certificate{}, fmt.Errorf("get certificate: %w", err)
	}
	if cert.UserID != userID {
		return models.Certificate{}, ErrForbidden
	}
	return cert, nil
}

func (s *learningService) fetchOllamaMessage(ctx context.Context, studentName, courseTitle string) string {
	if s.ollamaURL == "" {
		return ""
	}

	// Use a short independent timeout so this doesn't block the main request
	callCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
	defer cancel()

	prompt := fmt.Sprintf(`Generá una breve felicitación personalizada (máximo 120 caracteres) para %s que acaba de completar el curso "%s". Usá un tono cálido y profesional en español. No incluyas saludos ni despedidas, solo el mensaje principal.`, studentName, courseTitle)

	body := map[string]any{
		"model":  "llama3",
		"prompt": prompt,
		"stream": false,
	}
	jsonBody, _ := json.Marshal(body)

	url := fmt.Sprintf("%s/api/generate", s.ollamaURL)
	req, err := http.NewRequestWithContext(callCtx, http.MethodPost, url, bytes.NewReader(jsonBody))
	if err != nil {
		if s.logger != nil {
			s.logger.Warn("ollama request creation failed", "error", err)
		}
		return ""
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		if s.logger != nil {
			s.logger.Warn("ollama request failed", "error", err)
		}
		return ""
	}
	defer resp.Body.Close()

	var result struct {
		Response string `json:"response"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		if s.logger != nil {
			s.logger.Warn("ollama decode failed", "error", err)
		}
		return ""
	}

	msg := strings.TrimSpace(result.Response)
	if len(msg) > 200 {
		msg = msg[:200]
	}
	return msg
}

func (s *learningService) fetchCourseTitle(ctx context.Context, courseID string) (string, error) {
	url := fmt.Sprintf("%s/api/v1/courses/%s", s.courseServiceURL, courseID)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", fmt.Errorf("create request: %w", err)
	}
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("http request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("course-service returned status %d", resp.StatusCode)
	}

	var result struct {
		Title string `json:"title"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("decode course response: %w", err)
	}
	return result.Title, nil
}

func (s *learningService) fetchTotalLessons(ctx context.Context, courseID string) (int, error) {
	url := fmt.Sprintf("%s/api/v1/courses/%s/lessons/count", s.courseServiceURL, courseID)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return 0, fmt.Errorf("create request: %w", err)
	}

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return 0, fmt.Errorf("http request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return 0, fmt.Errorf("course-service returned status %d: %s", resp.StatusCode, string(body))
	}

	var result struct {
		Count int `json:"count"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return 0, fmt.Errorf("decode response: %w", err)
	}
	return result.Count, nil
}

func (s *learningService) ListCompletions(ctx context.Context, userID, courseID string) ([]models.LessonCompletion, error) {
	if strings.TrimSpace(userID) == "" || strings.TrimSpace(courseID) == "" {
		return nil, ErrInvalidInput
	}
	return s.repo.ListCompletions(ctx, userID, courseID)
}

func (s *learningService) ListAllProgress(ctx context.Context, role, courseID string) ([]models.CourseStudentProgress, error) {
	if role != "instructor" && role != "admin" {
		return nil, ErrForbidden
	}
	if strings.TrimSpace(courseID) == "" {
		return nil, ErrInvalidInput
	}
	return s.repo.ListAllProgress(ctx, courseID)
}

func (s *learningService) ListQuizzes(ctx context.Context, courseID string) ([]models.Quiz, error) {
	if strings.TrimSpace(courseID) == "" {
		return nil, ErrInvalidInput
	}
	return s.repo.ListQuizzes(ctx, courseID)
}

func (s *learningService) GetQuizByID(ctx context.Context, id string) (models.Quiz, error) {
	if strings.TrimSpace(id) == "" {
		return models.Quiz{}, ErrInvalidInput
	}
	quiz, err := s.repo.GetQuizByID(ctx, id)
	if err != nil {
		if err == pgx.ErrNoRows {
			return models.Quiz{}, ErrQuizNotFound
		}
		return models.Quiz{}, fmt.Errorf("get quiz: %w", err)
	}
	return quiz, nil
}

func (s *learningService) CreateQuiz(ctx context.Context, userID, role, courseID string, req models.CreateQuizRequest) (models.Quiz, error) {
	if role != "instructor" && role != "admin" {
		return models.Quiz{}, ErrForbidden
	}
	if strings.TrimSpace(courseID) == "" || strings.TrimSpace(req.Title) == "" {
		return models.Quiz{}, ErrInvalidInput
	}

	passingScore := req.PassingScore
	if passingScore <= 0 {
		passingScore = 70
	}
	attemptsAllowed := req.AttemptsAllowed
	if attemptsAllowed <= 0 {
		attemptsAllowed = 3
	}

	var moduleID *string
	if strings.TrimSpace(req.ModuleID) != "" {
		m := strings.TrimSpace(req.ModuleID)
		moduleID = &m
	}

	quiz, err := s.repo.CreateQuiz(ctx, models.Quiz{
		CourseID:        courseID,
		ModuleID:        moduleID,
		Title:           strings.TrimSpace(req.Title),
		Description:     strings.TrimSpace(req.Description),
		PassingScore:    passingScore,
		AttemptsAllowed: attemptsAllowed,
		IsActive:        true,
	})
	if err != nil {
		return models.Quiz{}, fmt.Errorf("create quiz: %w", err)
	}
	if s.logger != nil {
		s.logger.Info("quiz_created", "quiz_id", quiz.ID, "course_id", courseID, "user_id", userID)
	}
	return quiz, nil
}

func (s *learningService) UpdateQuiz(ctx context.Context, userID, role, id string, req models.UpdateQuizRequest) (models.Quiz, error) {
	if role != "instructor" && role != "admin" {
		return models.Quiz{}, ErrForbidden
	}
	if strings.TrimSpace(id) == "" || strings.TrimSpace(req.Title) == "" {
		return models.Quiz{}, ErrInvalidInput
	}

	existing, err := s.repo.GetQuizByID(ctx, id)
	if err != nil {
		if err == pgx.ErrNoRows {
			return models.Quiz{}, ErrQuizNotFound
		}
		return models.Quiz{}, fmt.Errorf("get quiz before update: %w", err)
	}

	if req.PassingScore <= 0 {
		req.PassingScore = existing.PassingScore
	}
	if req.AttemptsAllowed <= 0 {
		req.AttemptsAllowed = existing.AttemptsAllowed
	}

	updated, err := s.repo.UpdateQuiz(ctx, models.Quiz{
		ID:              id,
		Title:           strings.TrimSpace(req.Title),
		Description:     strings.TrimSpace(req.Description),
		PassingScore:    req.PassingScore,
		AttemptsAllowed: req.AttemptsAllowed,
		IsActive:        req.IsActive,
	})
	if err != nil {
		if err == pgx.ErrNoRows {
			return models.Quiz{}, ErrQuizNotFound
		}
		return models.Quiz{}, fmt.Errorf("update quiz: %w", err)
	}
	if s.logger != nil {
		s.logger.Info("quiz_updated", "quiz_id", updated.ID, "user_id", userID)
	}
	return updated, nil
}

func (s *learningService) DeleteQuiz(ctx context.Context, userID, role, id string) error {
	if role != "instructor" && role != "admin" {
		return ErrForbidden
	}
	if strings.TrimSpace(id) == "" {
		return ErrInvalidInput
	}
	if err := s.repo.DeleteQuiz(ctx, id); err != nil {
		if err == pgx.ErrNoRows {
			return ErrQuizNotFound
		}
		return fmt.Errorf("delete quiz: %w", err)
	}
	if s.logger != nil {
		s.logger.Info("quiz_deleted", "quiz_id", id, "user_id", userID)
	}
	return nil
}

func (s *learningService) SubmitAttempt(ctx context.Context, userID, quizID string, req models.SubmitAttemptRequest) (models.QuizAttempt, error) {
	if strings.TrimSpace(userID) == "" || strings.TrimSpace(quizID) == "" {
		return models.QuizAttempt{}, ErrInvalidInput
	}

	quiz, err := s.repo.GetQuizByID(ctx, quizID)
	if err != nil {
		if err == pgx.ErrNoRows {
			return models.QuizAttempt{}, ErrQuizNotFound
		}
		return models.QuizAttempt{}, fmt.Errorf("get quiz for attempt: %w", err)
	}

	count, err := s.repo.GetAttemptsCount(ctx, quizID, userID)
	if err != nil {
		return models.QuizAttempt{}, fmt.Errorf("count attempts: %w", err)
	}
	if count >= quiz.AttemptsAllowed {
		return models.QuizAttempt{}, ErrAttemptsExhausted
	}

	questions, err := s.repo.ListQuestions(ctx, quizID)
	if err != nil {
		return models.QuizAttempt{}, fmt.Errorf("list questions: %w", err)
	}

	totalPoints := 0
	earnedPoints := 0

	for _, q := range questions {
		totalPoints += q.Points
		userAnswers := req.Answers[q.ID]
		options, err := s.repo.ListOptions(ctx, q.ID)
		if err != nil {
			return models.QuizAttempt{}, fmt.Errorf("list options: %w", err)
		}

		correct := make(map[string]bool)
		for _, o := range options {
			if o.IsCorrect {
				correct[o.ID] = true
			}
		}

		userCorrect := 0
		for _, a := range userAnswers {
			if correct[a] {
				userCorrect++
			}
		}

		if userCorrect == len(correct) && len(userAnswers) == len(correct) {
			earnedPoints += q.Points
		}
	}

	score := 0.0
	if totalPoints > 0 {
		score = float64(earnedPoints) / float64(totalPoints) * 100
	}
	passed := score >= float64(quiz.PassingScore)

	now := time.Now().UTC()
	attempt, err := s.repo.CreateAttempt(ctx, models.QuizAttempt{
		UserID:        userID,
		QuizID:        quizID,
		Score:         score,
		Passed:        passed,
		StartedAt:     now,
		SubmittedAt:   &now,
		AttemptNumber: count + 1,
	})
	if err != nil {
		return models.QuizAttempt{}, fmt.Errorf("create attempt: %w", err)
	}
	if s.logger != nil {
		s.logger.Info("quiz_attempt_submitted", "quiz_id", quizID, "user_id", userID, "score", score, "passed", passed)
	}
	return attempt, nil
}

func (s *learningService) ListAttempts(ctx context.Context, userID, quizID string) ([]models.QuizAttempt, error) {
	if strings.TrimSpace(userID) == "" || strings.TrimSpace(quizID) == "" {
		return nil, ErrInvalidInput
	}
	return s.repo.ListAttempts(ctx, quizID, userID)
}

func (s *learningService) ListQuestions(ctx context.Context, quizID string) ([]models.QuizQuestion, error) {
	if strings.TrimSpace(quizID) == "" {
		return nil, ErrInvalidInput
	}
	return s.repo.ListQuestions(ctx, quizID)
}

func (s *learningService) CreateQuestion(ctx context.Context, userID, role, quizID string, req models.CreateQuestionRequest) (models.QuizQuestion, error) {
	if role != "instructor" && role != "admin" {
		return models.QuizQuestion{}, ErrForbidden
	}
	if strings.TrimSpace(quizID) == "" || strings.TrimSpace(req.Question) == "" {
		return models.QuizQuestion{}, ErrInvalidInput
	}
	question, err := s.repo.CreateQuestion(ctx, models.QuizQuestion{
		QuizID:       quizID,
		Question:     req.Question,
		QuestionType: req.QuestionType,
		Position:     req.Position,
		Points:       req.Points,
	})
	if err != nil {
		return models.QuizQuestion{}, fmt.Errorf("create question: %w", err)
	}
	if s.logger != nil {
		s.logger.Info("question_created", "question_id", question.ID, "quiz_id", quizID, "user_id", userID)
	}
	return question, nil
}

func (s *learningService) DeleteQuestion(ctx context.Context, userID, role, questionID string) error {
	if role != "instructor" && role != "admin" {
		return ErrForbidden
	}
	if strings.TrimSpace(questionID) == "" {
		return ErrInvalidInput
	}
	return s.repo.DeleteQuestion(ctx, questionID)
}

func (s *learningService) ListOptions(ctx context.Context, questionID string) ([]models.QuizOption, error) {
	if strings.TrimSpace(questionID) == "" {
		return nil, ErrInvalidInput
	}
	return s.repo.ListOptions(ctx, questionID)
}

func (s *learningService) CreateOption(ctx context.Context, userID, role, questionID string, req models.CreateOptionRequest) (models.QuizOption, error) {
	if role != "instructor" && role != "admin" {
		return models.QuizOption{}, ErrForbidden
	}
	if strings.TrimSpace(questionID) == "" || strings.TrimSpace(req.OptionText) == "" {
		return models.QuizOption{}, ErrInvalidInput
	}
	option, err := s.repo.CreateOption(ctx, models.QuizOption{
		QuestionID: questionID,
		OptionText: req.OptionText,
		IsCorrect:  req.IsCorrect,
		Position:   req.Position,
	})
	if err != nil {
		return models.QuizOption{}, fmt.Errorf("create option: %w", err)
	}
	if s.logger != nil {
		s.logger.Info("option_created", "option_id", option.ID, "question_id", questionID, "user_id", userID)
	}
	return option, nil
}
