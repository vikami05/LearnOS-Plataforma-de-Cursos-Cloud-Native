package models

import "time"

type Module struct {
	ID          string    `json:"id"`
	CourseID    string    `json:"course_id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Position    int       `json:"position"`
	IsPublished bool      `json:"is_published"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type CreateModuleRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Position    int    `json:"position"`
}

type UpdateModuleRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Position    int    `json:"position"`
	IsPublished bool   `json:"is_published"`
}

type Lesson struct {
	ID          string    `json:"id"`
	ModuleID    string    `json:"module_id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Content     string    `json:"content"`
	Position    int       `json:"position"`
	IsRequired  bool      `json:"is_required"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type CreateLessonRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Content     string `json:"content"`
	Position    int    `json:"position"`
	IsRequired  bool   `json:"is_required"`
}

type UpdateLessonRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Content     string `json:"content"`
	Position    int    `json:"position"`
	IsRequired  bool   `json:"is_required"`
}

type Material struct {
	ID          string    `json:"id"`
	LessonID    string    `json:"lesson_id"`
	MaterialType string   `json:"material_type"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	URL         string    `json:"url"`
	StorageKey  string    `json:"storage_key"`
	Position    int       `json:"position"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type CreateMaterialRequest struct {
	MaterialType string `json:"material_type"`
	Title        string `json:"title"`
	Description  string `json:"description"`
	URL          string `json:"url"`
	StorageKey   string `json:"storage_key"`
	Position     int    `json:"position"`
}

type UpdateMaterialRequest struct {
	MaterialType string `json:"material_type"`
	Title        string `json:"title"`
	Description  string `json:"description"`
	URL          string `json:"url"`
	StorageKey   string `json:"storage_key"`
	Position     int    `json:"position"`
}
