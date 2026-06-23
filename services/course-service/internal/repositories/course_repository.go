package repositories

import (
	"context"

	"course-service/internal/models"
)

type CourseRepository interface {
	List(ctx context.Context) ([]models.Course, error)
	GetByID(ctx context.Context, id string) (models.Course, error)
	Create(ctx context.Context, course models.Course) (models.Course, error)
	Update(ctx context.Context, course models.Course) (models.Course, error)
	Delete(ctx context.Context, id string) error

	ListModules(ctx context.Context, courseID string) ([]models.Module, error)
	GetModuleByID(ctx context.Context, id string) (models.Module, error)
	CreateModule(ctx context.Context, module models.Module) (models.Module, error)
	UpdateModule(ctx context.Context, module models.Module) (models.Module, error)
	DeleteModule(ctx context.Context, id string) error

	CountLessonsByCourseID(ctx context.Context, courseID string) (int, error)
	ListLessons(ctx context.Context, moduleID string) ([]models.Lesson, error)
	GetLessonByID(ctx context.Context, id string) (models.Lesson, error)
	CreateLesson(ctx context.Context, lesson models.Lesson) (models.Lesson, error)
	UpdateLesson(ctx context.Context, lesson models.Lesson) (models.Lesson, error)
	DeleteLesson(ctx context.Context, id string) error

	ListMaterials(ctx context.Context, lessonID string) ([]models.Material, error)
	GetMaterialByID(ctx context.Context, id string) (models.Material, error)
	CreateMaterial(ctx context.Context, material models.Material) (models.Material, error)
	UpdateMaterial(ctx context.Context, material models.Material) (models.Material, error)
	DeleteMaterial(ctx context.Context, id string) error
}
