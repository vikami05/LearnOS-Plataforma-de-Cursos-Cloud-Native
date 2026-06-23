package services

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	"course-service/internal/models"
	"course-service/internal/repositories"

	"github.com/jackc/pgx/v5"
)

type CourseService interface {
	List(ctx context.Context) ([]models.Course, error)
	GetByID(ctx context.Context, id string) (models.Course, error)
	Create(ctx context.Context, userID, role string, req models.CreateCourseRequest) (models.Course, error)
	Update(ctx context.Context, userID, role, id string, req models.UpdateCourseRequest) (models.Course, error)
	Delete(ctx context.Context, userID, role, id string) error

	ListModules(ctx context.Context, courseID string) ([]models.Module, error)
	GetModuleByID(ctx context.Context, id string) (models.Module, error)
	CreateModule(ctx context.Context, userID, role, courseID string, req models.CreateModuleRequest) (models.Module, error)
	UpdateModule(ctx context.Context, userID, role, id string, req models.UpdateModuleRequest) (models.Module, error)
	DeleteModule(ctx context.Context, userID, role, id string) error

	CountLessonsByCourseID(ctx context.Context, courseID string) (int, error)
	ListLessons(ctx context.Context, moduleID string) ([]models.Lesson, error)
	GetLessonByID(ctx context.Context, id string) (models.Lesson, error)
	CreateLesson(ctx context.Context, userID, role, moduleID string, req models.CreateLessonRequest) (models.Lesson, error)
	UpdateLesson(ctx context.Context, userID, role, id string, req models.UpdateLessonRequest) (models.Lesson, error)
	DeleteLesson(ctx context.Context, userID, role, id string) error

	ListMaterials(ctx context.Context, lessonID string) ([]models.Material, error)
	GetMaterialByID(ctx context.Context, id string) (models.Material, error)
	CreateMaterial(ctx context.Context, userID, role, lessonID string, req models.CreateMaterialRequest) (models.Material, error)
	UpdateMaterial(ctx context.Context, userID, role, id string, req models.UpdateMaterialRequest) (models.Material, error)
	DeleteMaterial(ctx context.Context, userID, role, id string) error
}

type courseService struct {
	repo   repositories.CourseRepository
	logger *slog.Logger
}

func NewCourseService(repo repositories.CourseRepository, logger *slog.Logger) CourseService {
	return &courseService{repo: repo, logger: logger}
}

func (s *courseService) List(ctx context.Context) ([]models.Course, error) {
	return s.repo.List(ctx)
}

func (s *courseService) GetByID(ctx context.Context, id string) (models.Course, error) {
	if strings.TrimSpace(id) == "" {
		return models.Course{}, ErrInvalidInput
	}

	course, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if err == pgx.ErrNoRows {
			return models.Course{}, ErrCourseNotFound
		}
		return models.Course{}, fmt.Errorf("get course: %w", err)
	}

	return course, nil
}

func (s *courseService) Create(ctx context.Context, userID, role string, req models.CreateCourseRequest) (models.Course, error) {
	if !canWriteCourses(role) {
		return models.Course{}, ErrForbidden
	}

	req.Title = strings.TrimSpace(req.Title)
	req.Description = strings.TrimSpace(req.Description)
	if req.Title == "" {
		return models.Course{}, ErrInvalidInput
	}

	created, err := s.repo.Create(ctx, models.Course{
		Title:       req.Title,
		Description: req.Description,
		CreatedBy:   userID,
	})
	if err != nil {
		return models.Course{}, fmt.Errorf("create course: %w", err)
	}
	if s.logger != nil {
		s.logger.Info("course_created", "course_id", created.ID, "user_id", userID)
	}

	return created, nil
}

func (s *courseService) Update(ctx context.Context, userID, role, id string, req models.UpdateCourseRequest) (models.Course, error) {
	if !canWriteCourses(role) {
		return models.Course{}, ErrForbidden
	}

	req.Title = strings.TrimSpace(req.Title)
	req.Description = strings.TrimSpace(req.Description)
	if strings.TrimSpace(id) == "" || req.Title == "" {
		return models.Course{}, ErrInvalidInput
	}

	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if err == pgx.ErrNoRows {
			return models.Course{}, ErrCourseNotFound
		}
		return models.Course{}, fmt.Errorf("get course before update: %w", err)
	}
	if role != "admin" && existing.CreatedBy != userID {
		return models.Course{}, ErrForbidden
	}

	updated, err := s.repo.Update(ctx, models.Course{ID: id, Title: req.Title, Description: req.Description})
	if err != nil {
		if err == pgx.ErrNoRows {
			return models.Course{}, ErrCourseNotFound
		}
		return models.Course{}, fmt.Errorf("update course: %w", err)
	}
	if s.logger != nil {
		s.logger.Info("course_updated", "course_id", updated.ID, "user_id", userID)
	}

	return updated, nil
}

func (s *courseService) Delete(ctx context.Context, userID, role, id string) error {
	if !canWriteCourses(role) {
		return ErrForbidden
	}

	if strings.TrimSpace(id) == "" {
		return ErrInvalidInput
	}

	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if err == pgx.ErrNoRows {
			return ErrCourseNotFound
		}
		return fmt.Errorf("get course before delete: %w", err)
	}
	if role != "admin" && existing.CreatedBy != userID {
		return ErrForbidden
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		if err == pgx.ErrNoRows {
			return ErrCourseNotFound
		}
		return fmt.Errorf("delete course: %w", err)
	}
	if s.logger != nil {
		s.logger.Info("course_deleted", "course_id", id, "user_id", userID)
	}

	return nil
}

func (s *courseService) ListModules(ctx context.Context, courseID string) ([]models.Module, error) {
	if strings.TrimSpace(courseID) == "" {
		return nil, ErrInvalidInput
	}
	return s.repo.ListModules(ctx, courseID)
}

func (s *courseService) GetModuleByID(ctx context.Context, id string) (models.Module, error) {
	if strings.TrimSpace(id) == "" {
		return models.Module{}, ErrInvalidInput
	}
	module, err := s.repo.GetModuleByID(ctx, id)
	if err != nil {
		if err == pgx.ErrNoRows {
			return models.Module{}, ErrModuleNotFound
		}
		return models.Module{}, fmt.Errorf("get module: %w", err)
	}
	return module, nil
}

func (s *courseService) CreateModule(ctx context.Context, userID, role, courseID string, req models.CreateModuleRequest) (models.Module, error) {
	if !canWriteCourses(role) {
		return models.Module{}, ErrForbidden
	}
	if strings.TrimSpace(courseID) == "" || strings.TrimSpace(req.Title) == "" {
		return models.Module{}, ErrInvalidInput
	}
	existing, err := s.repo.GetByID(ctx, courseID)
	if err != nil {
		if err == pgx.ErrNoRows {
			return models.Module{}, ErrCourseNotFound
		}
		return models.Module{}, fmt.Errorf("get course for module: %w", err)
	}
	if role != "admin" && existing.CreatedBy != userID {
		return models.Module{}, ErrForbidden
	}
	req.Title = strings.TrimSpace(req.Title)
	req.Description = strings.TrimSpace(req.Description)

	created, err := s.repo.CreateModule(ctx, models.Module{
		CourseID:    courseID,
		Title:       req.Title,
		Description: req.Description,
		Position:    req.Position,
	})
	if err != nil {
		return models.Module{}, fmt.Errorf("create module: %w", err)
	}
	if s.logger != nil {
		s.logger.Info("module_created", "module_id", created.ID, "course_id", courseID, "user_id", userID)
	}
	return created, nil
}

func (s *courseService) UpdateModule(ctx context.Context, userID, role, id string, req models.UpdateModuleRequest) (models.Module, error) {
	if !canWriteCourses(role) {
		return models.Module{}, ErrForbidden
	}
	if strings.TrimSpace(id) == "" || strings.TrimSpace(req.Title) == "" {
		return models.Module{}, ErrInvalidInput
	}
	existing, err := s.repo.GetModuleByID(ctx, id)
	if err != nil {
		if err == pgx.ErrNoRows {
			return models.Module{}, ErrModuleNotFound
		}
		return models.Module{}, fmt.Errorf("get module before update: %w", err)
	}
	if err := s.canModifyCourse(ctx, role, userID, existing.CourseID); err != nil {
		return models.Module{}, err
	}
	req.Title = strings.TrimSpace(req.Title)
	req.Description = strings.TrimSpace(req.Description)

	updated, err := s.repo.UpdateModule(ctx, models.Module{
		ID:          id,
		Title:       req.Title,
		Description: req.Description,
		Position:    req.Position,
		IsPublished: req.IsPublished,
	})
	if err != nil {
		if err == pgx.ErrNoRows {
			return models.Module{}, ErrModuleNotFound
		}
		return models.Module{}, fmt.Errorf("update module: %w", err)
	}
	if s.logger != nil {
		s.logger.Info("module_updated", "module_id", updated.ID, "user_id", userID)
	}
	return updated, nil
}

func (s *courseService) DeleteModule(ctx context.Context, userID, role, id string) error {
	if !canWriteCourses(role) {
		return ErrForbidden
	}
	if strings.TrimSpace(id) == "" {
		return ErrInvalidInput
	}
	existing, err := s.repo.GetModuleByID(ctx, id)
	if err != nil {
		if err == pgx.ErrNoRows {
			return ErrModuleNotFound
		}
		return fmt.Errorf("get module before delete: %w", err)
	}
	if err := s.canModifyCourse(ctx, role, userID, existing.CourseID); err != nil {
		return err
	}
	if err := s.repo.DeleteModule(ctx, id); err != nil {
		if err == pgx.ErrNoRows {
			return ErrModuleNotFound
		}
		return fmt.Errorf("delete module: %w", err)
	}
	if s.logger != nil {
		s.logger.Info("module_deleted", "module_id", id, "user_id", userID)
	}
	return nil
}

func (s *courseService) CountLessonsByCourseID(ctx context.Context, courseID string) (int, error) {
	if strings.TrimSpace(courseID) == "" {
		return 0, ErrInvalidInput
	}
	return s.repo.CountLessonsByCourseID(ctx, courseID)
}

func (s *courseService) ListLessons(ctx context.Context, moduleID string) ([]models.Lesson, error) {
	if strings.TrimSpace(moduleID) == "" {
		return nil, ErrInvalidInput
	}
	return s.repo.ListLessons(ctx, moduleID)
}

func (s *courseService) GetLessonByID(ctx context.Context, id string) (models.Lesson, error) {
	if strings.TrimSpace(id) == "" {
		return models.Lesson{}, ErrInvalidInput
	}
	lesson, err := s.repo.GetLessonByID(ctx, id)
	if err != nil {
		if err == pgx.ErrNoRows {
			return models.Lesson{}, ErrLessonNotFound
		}
		return models.Lesson{}, fmt.Errorf("get lesson: %w", err)
	}
	return lesson, nil
}

func (s *courseService) CreateLesson(ctx context.Context, userID, role, moduleID string, req models.CreateLessonRequest) (models.Lesson, error) {
	if !canWriteCourses(role) {
		return models.Lesson{}, ErrForbidden
	}
	if strings.TrimSpace(moduleID) == "" || strings.TrimSpace(req.Title) == "" {
		return models.Lesson{}, ErrInvalidInput
	}
	if err := s.canModifyModule(ctx, role, userID, moduleID); err != nil {
		return models.Lesson{}, err
	}
	req.Title = strings.TrimSpace(req.Title)
	req.Description = strings.TrimSpace(req.Description)
	req.Content = strings.TrimSpace(req.Content)

	created, err := s.repo.CreateLesson(ctx, models.Lesson{
		ModuleID:    moduleID,
		Title:       req.Title,
		Description: req.Description,
		Content:     req.Content,
		Position:    req.Position,
		IsRequired:  req.IsRequired,
	})
	if err != nil {
		return models.Lesson{}, fmt.Errorf("create lesson: %w", err)
	}
	if s.logger != nil {
		s.logger.Info("lesson_created", "lesson_id", created.ID, "module_id", moduleID, "user_id", userID)
	}
	return created, nil
}

func (s *courseService) UpdateLesson(ctx context.Context, userID, role, id string, req models.UpdateLessonRequest) (models.Lesson, error) {
	if !canWriteCourses(role) {
		return models.Lesson{}, ErrForbidden
	}
	if strings.TrimSpace(id) == "" || strings.TrimSpace(req.Title) == "" {
		return models.Lesson{}, ErrInvalidInput
	}
	existing, err := s.repo.GetLessonByID(ctx, id)
	if err != nil {
		if err == pgx.ErrNoRows {
			return models.Lesson{}, ErrLessonNotFound
		}
		return models.Lesson{}, fmt.Errorf("get lesson before update: %w", err)
	}
	if err := s.canModifyModule(ctx, role, userID, existing.ModuleID); err != nil {
		return models.Lesson{}, err
	}
	req.Title = strings.TrimSpace(req.Title)
	req.Description = strings.TrimSpace(req.Description)
	req.Content = strings.TrimSpace(req.Content)

	updated, err := s.repo.UpdateLesson(ctx, models.Lesson{
		ID:          id,
		Title:       req.Title,
		Description: req.Description,
		Content:     req.Content,
		Position:    req.Position,
		IsRequired:  req.IsRequired,
	})
	if err != nil {
		if err == pgx.ErrNoRows {
			return models.Lesson{}, ErrLessonNotFound
		}
		return models.Lesson{}, fmt.Errorf("update lesson: %w", err)
	}
	if s.logger != nil {
		s.logger.Info("lesson_updated", "lesson_id", updated.ID, "user_id", userID)
	}
	return updated, nil
}

func (s *courseService) DeleteLesson(ctx context.Context, userID, role, id string) error {
	if !canWriteCourses(role) {
		return ErrForbidden
	}
	if strings.TrimSpace(id) == "" {
		return ErrInvalidInput
	}
	existing, err := s.repo.GetLessonByID(ctx, id)
	if err != nil {
		if err == pgx.ErrNoRows {
			return ErrLessonNotFound
		}
		return fmt.Errorf("get lesson before delete: %w", err)
	}
	if err := s.canModifyModule(ctx, role, userID, existing.ModuleID); err != nil {
		return err
	}
	if err := s.repo.DeleteLesson(ctx, id); err != nil {
		if err == pgx.ErrNoRows {
			return ErrLessonNotFound
		}
		return fmt.Errorf("delete lesson: %w", err)
	}
	if s.logger != nil {
		s.logger.Info("lesson_deleted", "lesson_id", id, "user_id", userID)
	}
	return nil
}

func (s *courseService) ListMaterials(ctx context.Context, lessonID string) ([]models.Material, error) {
	if strings.TrimSpace(lessonID) == "" {
		return nil, ErrInvalidInput
	}
	return s.repo.ListMaterials(ctx, lessonID)
}

func (s *courseService) GetMaterialByID(ctx context.Context, id string) (models.Material, error) {
	if strings.TrimSpace(id) == "" {
		return models.Material{}, ErrInvalidInput
	}
	material, err := s.repo.GetMaterialByID(ctx, id)
	if err != nil {
		if err == pgx.ErrNoRows {
			return models.Material{}, ErrMaterialNotFound
		}
		return models.Material{}, fmt.Errorf("get material: %w", err)
	}
	return material, nil
}

func (s *courseService) CreateMaterial(ctx context.Context, userID, role, lessonID string, req models.CreateMaterialRequest) (models.Material, error) {
	if !canWriteCourses(role) {
		return models.Material{}, ErrForbidden
	}
	if strings.TrimSpace(lessonID) == "" || strings.TrimSpace(req.Title) == "" {
		return models.Material{}, ErrInvalidInput
	}
	if err := s.canModifyLesson(ctx, role, userID, lessonID); err != nil {
		return models.Material{}, err
	}
	req.Title = strings.TrimSpace(req.Title)
	req.Description = strings.TrimSpace(req.Description)
	req.URL = strings.TrimSpace(req.URL)
	req.StorageKey = strings.TrimSpace(req.StorageKey)

	created, err := s.repo.CreateMaterial(ctx, models.Material{
		LessonID:     lessonID,
		MaterialType: req.MaterialType,
		Title:        req.Title,
		Description:  req.Description,
		URL:          req.URL,
		StorageKey:   req.StorageKey,
		Position:     req.Position,
	})
	if err != nil {
		return models.Material{}, fmt.Errorf("create material: %w", err)
	}
	if s.logger != nil {
		s.logger.Info("material_created", "material_id", created.ID, "lesson_id", lessonID, "user_id", userID)
	}
	return created, nil
}

func (s *courseService) UpdateMaterial(ctx context.Context, userID, role, id string, req models.UpdateMaterialRequest) (models.Material, error) {
	if !canWriteCourses(role) {
		return models.Material{}, ErrForbidden
	}
	if strings.TrimSpace(id) == "" || strings.TrimSpace(req.Title) == "" {
		return models.Material{}, ErrInvalidInput
	}
	existing, err := s.repo.GetMaterialByID(ctx, id)
	if err != nil {
		if err == pgx.ErrNoRows {
			return models.Material{}, ErrMaterialNotFound
		}
		return models.Material{}, fmt.Errorf("get material before update: %w", err)
	}
	if err := s.canModifyLesson(ctx, role, userID, existing.LessonID); err != nil {
		return models.Material{}, err
	}
	req.Title = strings.TrimSpace(req.Title)
	req.Description = strings.TrimSpace(req.Description)
	req.URL = strings.TrimSpace(req.URL)
	req.StorageKey = strings.TrimSpace(req.StorageKey)

	updated, err := s.repo.UpdateMaterial(ctx, models.Material{
		ID:           id,
		MaterialType: req.MaterialType,
		Title:        req.Title,
		Description:  req.Description,
		URL:          req.URL,
		StorageKey:   req.StorageKey,
		Position:     req.Position,
	})
	if err != nil {
		if err == pgx.ErrNoRows {
			return models.Material{}, ErrMaterialNotFound
		}
		return models.Material{}, fmt.Errorf("update material: %w", err)
	}
	if s.logger != nil {
		s.logger.Info("material_updated", "material_id", updated.ID, "user_id", userID)
	}
	return updated, nil
}

func (s *courseService) DeleteMaterial(ctx context.Context, userID, role, id string) error {
	if !canWriteCourses(role) {
		return ErrForbidden
	}
	if strings.TrimSpace(id) == "" {
		return ErrInvalidInput
	}
	existing, err := s.repo.GetMaterialByID(ctx, id)
	if err != nil {
		if err == pgx.ErrNoRows {
			return ErrMaterialNotFound
		}
		return fmt.Errorf("get material before delete: %w", err)
	}
	if err := s.canModifyLesson(ctx, role, userID, existing.LessonID); err != nil {
		return err
	}
	if err := s.repo.DeleteMaterial(ctx, id); err != nil {
		if err == pgx.ErrNoRows {
			return ErrMaterialNotFound
		}
		return fmt.Errorf("delete material: %w", err)
	}
	if s.logger != nil {
		s.logger.Info("material_deleted", "material_id", id, "user_id", userID)
	}
	return nil
}

func (s *courseService) canModifyCourse(ctx context.Context, role, userID, courseID string) error {
	if role == "admin" {
		return nil
	}
	course, err := s.repo.GetByID(ctx, courseID)
	if err != nil {
		if err == pgx.ErrNoRows {
			return ErrCourseNotFound
		}
		return fmt.Errorf("get course for ownership: %w", err)
	}
	if course.CreatedBy != userID {
		return ErrForbidden
	}
	return nil
}

func (s *courseService) canModifyModule(ctx context.Context, role, userID, moduleID string) error {
	if role == "admin" {
		return nil
	}
	module, err := s.repo.GetModuleByID(ctx, moduleID)
	if err != nil {
		if err == pgx.ErrNoRows {
			return ErrModuleNotFound
		}
		return fmt.Errorf("get module for ownership: %w", err)
	}
	return s.canModifyCourse(ctx, role, userID, module.CourseID)
}

func (s *courseService) canModifyLesson(ctx context.Context, role, userID, lessonID string) error {
	if role == "admin" {
		return nil
	}
	lesson, err := s.repo.GetLessonByID(ctx, lessonID)
	if err != nil {
		if err == pgx.ErrNoRows {
			return ErrLessonNotFound
		}
		return fmt.Errorf("get lesson for ownership: %w", err)
	}
	return s.canModifyModule(ctx, role, userID, lesson.ModuleID)
}

func canWriteCourses(role string) bool {
	return role == "instructor" || role == "admin"
}
