package postgres

import (
	"context"
	"fmt"

	"course-service/internal/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type CourseRepository struct {
	pool *pgxpool.Pool
}

func NewCourseRepository(pool *pgxpool.Pool) *CourseRepository {
	return &CourseRepository{pool: pool}
}

func (r *CourseRepository) List(ctx context.Context) ([]models.Course, error) {
	query := `
SELECT id::text, title, description, created_by, created_at, updated_at
FROM courses
ORDER BY created_at DESC`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list courses: %w", err)
	}
	defer rows.Close()

	courses := make([]models.Course, 0)
	for rows.Next() {
		var course models.Course
		if err := rows.Scan(&course.ID, &course.Title, &course.Description, &course.CreatedBy, &course.CreatedAt, &course.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan course: %w", err)
		}
		courses = append(courses, course)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list courses rows: %w", err)
	}

	return courses, nil
}

func (r *CourseRepository) GetByID(ctx context.Context, id string) (models.Course, error) {
	query := `
SELECT id::text, title, description, created_by, created_at, updated_at
FROM courses
WHERE id = $1`

	var course models.Course
	err := r.pool.QueryRow(ctx, query, id).Scan(&course.ID, &course.Title, &course.Description, &course.CreatedBy, &course.CreatedAt, &course.UpdatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return models.Course{}, pgx.ErrNoRows
		}
		return models.Course{}, fmt.Errorf("get course by id: %w", err)
	}

	return course, nil
}

func (r *CourseRepository) Create(ctx context.Context, course models.Course) (models.Course, error) {
	query := `
INSERT INTO courses (title, description, created_by)
VALUES ($1, $2, $3)
RETURNING id::text, title, description, created_by, created_at, updated_at`

	var created models.Course
	err := r.pool.QueryRow(ctx, query, course.Title, course.Description, course.CreatedBy).Scan(
		&created.ID, &created.Title, &created.Description, &created.CreatedBy, &created.CreatedAt, &created.UpdatedAt,
	)
	if err != nil {
		return models.Course{}, fmt.Errorf("create course: %w", err)
	}

	return created, nil
}

func (r *CourseRepository) Update(ctx context.Context, course models.Course) (models.Course, error) {
	query := `
UPDATE courses
SET title = $1,
    description = $2,
    updated_at = NOW()
WHERE id = $3
RETURNING id::text, title, description, created_by, created_at, updated_at`

	var updated models.Course
	err := r.pool.QueryRow(ctx, query, course.Title, course.Description, course.ID).Scan(
		&updated.ID, &updated.Title, &updated.Description, &updated.CreatedBy, &updated.CreatedAt, &updated.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return models.Course{}, pgx.ErrNoRows
		}
		return models.Course{}, fmt.Errorf("update course: %w", err)
	}

	return updated, nil
}

func (r *CourseRepository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM courses WHERE id = $1`
	cmd, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete course: %w", err)
	}
	if cmd.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

func (r *CourseRepository) ListModules(ctx context.Context, courseID string) ([]models.Module, error) {
	query := `
SELECT id::text, course_id::text, title, description, position, is_published, created_at, updated_at
FROM course_modules
WHERE course_id = $1
ORDER BY position ASC`

	rows, err := r.pool.Query(ctx, query, courseID)
	if err != nil {
		return nil, fmt.Errorf("list modules: %w", err)
	}
	defer rows.Close()

	modules := make([]models.Module, 0)
	for rows.Next() {
		var module models.Module
		if err := rows.Scan(&module.ID, &module.CourseID, &module.Title, &module.Description, &module.Position, &module.IsPublished, &module.CreatedAt, &module.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan module: %w", err)
		}
		modules = append(modules, module)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list modules rows: %w", err)
	}

	return modules, nil
}

func (r *CourseRepository) GetModuleByID(ctx context.Context, id string) (models.Module, error) {
	query := `
SELECT id::text, course_id::text, title, description, position, is_published, created_at, updated_at
FROM course_modules
WHERE id = $1`

	var module models.Module
	err := r.pool.QueryRow(ctx, query, id).Scan(&module.ID, &module.CourseID, &module.Title, &module.Description, &module.Position, &module.IsPublished, &module.CreatedAt, &module.UpdatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return models.Module{}, pgx.ErrNoRows
		}
		return models.Module{}, fmt.Errorf("get module by id: %w", err)
	}

	return module, nil
}

func (r *CourseRepository) CreateModule(ctx context.Context, module models.Module) (models.Module, error) {
	query := `
INSERT INTO course_modules (course_id, title, description, position, is_published)
VALUES ($1, $2, $3, $4, $5)
RETURNING id::text, course_id::text, title, description, position, is_published, created_at, updated_at`

	var created models.Module
	err := r.pool.QueryRow(ctx, query, module.CourseID, module.Title, module.Description, module.Position, module.IsPublished).Scan(
		&created.ID, &created.CourseID, &created.Title, &created.Description, &created.Position, &created.IsPublished, &created.CreatedAt, &created.UpdatedAt,
	)
	if err != nil {
		return models.Module{}, fmt.Errorf("create module: %w", err)
	}

	return created, nil
}

func (r *CourseRepository) UpdateModule(ctx context.Context, module models.Module) (models.Module, error) {
	query := `
UPDATE course_modules
SET title = $1,
    description = $2,
    position = $3,
    is_published = $4,
    updated_at = NOW()
WHERE id = $5
RETURNING id::text, course_id::text, title, description, position, is_published, created_at, updated_at`

	var updated models.Module
	err := r.pool.QueryRow(ctx, query, module.Title, module.Description, module.Position, module.IsPublished, module.ID).Scan(
		&updated.ID, &updated.CourseID, &updated.Title, &updated.Description, &updated.Position, &updated.IsPublished, &updated.CreatedAt, &updated.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return models.Module{}, pgx.ErrNoRows
		}
		return models.Module{}, fmt.Errorf("update module: %w", err)
	}

	return updated, nil
}

func (r *CourseRepository) DeleteModule(ctx context.Context, id string) error {
	cmd, err := r.pool.Exec(ctx, `DELETE FROM course_modules WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete module: %w", err)
	}
	if cmd.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

func (r *CourseRepository) CountLessonsByCourseID(ctx context.Context, courseID string) (int, error) {
	query := `
SELECT COUNT(cl.id)
FROM course_lessons cl
JOIN course_modules cm ON cl.module_id = cm.id
WHERE cm.course_id = $1`

	var count int
	err := r.pool.QueryRow(ctx, query, courseID).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("count lessons by course: %w", err)
	}
	return count, nil
}

func (r *CourseRepository) ListLessons(ctx context.Context, moduleID string) ([]models.Lesson, error) {
	query := `
SELECT id::text, module_id::text, title, description, content, position, is_required, created_at, updated_at
FROM course_lessons
WHERE module_id = $1
ORDER BY position ASC`

	rows, err := r.pool.Query(ctx, query, moduleID)
	if err != nil {
		return nil, fmt.Errorf("list lessons: %w", err)
	}
	defer rows.Close()

	lessons := make([]models.Lesson, 0)
	for rows.Next() {
		var lesson models.Lesson
		if err := rows.Scan(&lesson.ID, &lesson.ModuleID, &lesson.Title, &lesson.Description, &lesson.Content, &lesson.Position, &lesson.IsRequired, &lesson.CreatedAt, &lesson.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan lesson: %w", err)
		}
		lessons = append(lessons, lesson)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list lessons rows: %w", err)
	}

	return lessons, nil
}

func (r *CourseRepository) GetLessonByID(ctx context.Context, id string) (models.Lesson, error) {
	query := `
SELECT id::text, module_id::text, title, description, content, position, is_required, created_at, updated_at
FROM course_lessons
WHERE id = $1`

	var lesson models.Lesson
	err := r.pool.QueryRow(ctx, query, id).Scan(&lesson.ID, &lesson.ModuleID, &lesson.Title, &lesson.Description, &lesson.Content, &lesson.Position, &lesson.IsRequired, &lesson.CreatedAt, &lesson.UpdatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return models.Lesson{}, pgx.ErrNoRows
		}
		return models.Lesson{}, fmt.Errorf("get lesson by id: %w", err)
	}

	return lesson, nil
}

func (r *CourseRepository) CreateLesson(ctx context.Context, lesson models.Lesson) (models.Lesson, error) {
	query := `
INSERT INTO course_lessons (module_id, title, description, content, position, is_required)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING id::text, module_id::text, title, description, content, position, is_required, created_at, updated_at`

	var created models.Lesson
	err := r.pool.QueryRow(ctx, query, lesson.ModuleID, lesson.Title, lesson.Description, lesson.Content, lesson.Position, lesson.IsRequired).Scan(
		&created.ID, &created.ModuleID, &created.Title, &created.Description, &created.Content, &created.Position, &created.IsRequired, &created.CreatedAt, &created.UpdatedAt,
	)
	if err != nil {
		return models.Lesson{}, fmt.Errorf("create lesson: %w", err)
	}

	return created, nil
}

func (r *CourseRepository) UpdateLesson(ctx context.Context, lesson models.Lesson) (models.Lesson, error) {
	query := `
UPDATE course_lessons
SET title = $1,
    description = $2,
    content = $3,
    position = $4,
    is_required = $5,
    updated_at = NOW()
WHERE id = $6
RETURNING id::text, module_id::text, title, description, content, position, is_required, created_at, updated_at`

	var updated models.Lesson
	err := r.pool.QueryRow(ctx, query, lesson.Title, lesson.Description, lesson.Content, lesson.Position, lesson.IsRequired, lesson.ID).Scan(
		&updated.ID, &updated.ModuleID, &updated.Title, &updated.Description, &updated.Content, &updated.Position, &updated.IsRequired, &updated.CreatedAt, &updated.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return models.Lesson{}, pgx.ErrNoRows
		}
		return models.Lesson{}, fmt.Errorf("update lesson: %w", err)
	}

	return updated, nil
}

func (r *CourseRepository) DeleteLesson(ctx context.Context, id string) error {
	cmd, err := r.pool.Exec(ctx, `DELETE FROM course_lessons WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete lesson: %w", err)
	}
	if cmd.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

func (r *CourseRepository) ListMaterials(ctx context.Context, lessonID string) ([]models.Material, error) {
	query := `
SELECT id::text, lesson_id::text, material_type, title, description, url, storage_key, position, created_at, updated_at
FROM lesson_materials
WHERE lesson_id = $1
ORDER BY position ASC`

	rows, err := r.pool.Query(ctx, query, lessonID)
	if err != nil {
		return nil, fmt.Errorf("list materials: %w", err)
	}
	defer rows.Close()

	materials := make([]models.Material, 0)
	for rows.Next() {
		var material models.Material
		if err := rows.Scan(&material.ID, &material.LessonID, &material.MaterialType, &material.Title, &material.Description, &material.URL, &material.StorageKey, &material.Position, &material.CreatedAt, &material.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan material: %w", err)
		}
		materials = append(materials, material)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list materials rows: %w", err)
	}

	return materials, nil
}

func (r *CourseRepository) GetMaterialByID(ctx context.Context, id string) (models.Material, error) {
	query := `
SELECT id::text, lesson_id::text, material_type, title, description, url, storage_key, position, created_at, updated_at
FROM lesson_materials
WHERE id = $1`

	var material models.Material
	err := r.pool.QueryRow(ctx, query, id).Scan(&material.ID, &material.LessonID, &material.MaterialType, &material.Title, &material.Description, &material.URL, &material.StorageKey, &material.Position, &material.CreatedAt, &material.UpdatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return models.Material{}, pgx.ErrNoRows
		}
		return models.Material{}, fmt.Errorf("get material by id: %w", err)
	}

	return material, nil
}

func (r *CourseRepository) CreateMaterial(ctx context.Context, material models.Material) (models.Material, error) {
	query := `
INSERT INTO lesson_materials (lesson_id, material_type, title, description, url, storage_key, position)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING id::text, lesson_id::text, material_type, title, description, url, storage_key, position, created_at, updated_at`

	var created models.Material
	err := r.pool.QueryRow(ctx, query, material.LessonID, material.MaterialType, material.Title, material.Description, material.URL, material.StorageKey, material.Position).Scan(
		&created.ID, &created.LessonID, &created.MaterialType, &created.Title, &created.Description, &created.URL, &created.StorageKey, &created.Position, &created.CreatedAt, &created.UpdatedAt,
	)
	if err != nil {
		return models.Material{}, fmt.Errorf("create material: %w", err)
	}

	return created, nil
}

func (r *CourseRepository) UpdateMaterial(ctx context.Context, material models.Material) (models.Material, error) {
	query := `
UPDATE lesson_materials
SET material_type = $1,
    title = $2,
    description = $3,
    url = $4,
    storage_key = $5,
    position = $6,
    updated_at = NOW()
WHERE id = $7
RETURNING id::text, lesson_id::text, material_type, title, description, url, storage_key, position, created_at, updated_at`

	var updated models.Material
	err := r.pool.QueryRow(ctx, query, material.MaterialType, material.Title, material.Description, material.URL, material.StorageKey, material.Position, material.ID).Scan(
		&updated.ID, &updated.LessonID, &updated.MaterialType, &updated.Title, &updated.Description, &updated.URL, &updated.StorageKey, &updated.Position, &updated.CreatedAt, &updated.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return models.Material{}, pgx.ErrNoRows
		}
		return models.Material{}, fmt.Errorf("update material: %w", err)
	}

	return updated, nil
}

func (r *CourseRepository) DeleteMaterial(ctx context.Context, id string) error {
	cmd, err := r.pool.Exec(ctx, `DELETE FROM lesson_materials WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete material: %w", err)
	}
	if cmd.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}
