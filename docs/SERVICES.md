# Services Overview

## api-gateway

Public entrypoint for the platform.

### Responsibilities

- proxy auth and course traffic;
- validate JWT on protected routes;
- apply rate limiting;
- expose health and metrics.

### Public endpoints

- `GET /healthz`
- `GET /metrics`
- `ANY /api/v1/auth/*`
- `GET /api/v1/me`
- `GET /api/v1/courses`
- `GET /api/v1/courses/:id`
- `POST /api/v1/courses`
- `PUT /api/v1/courses/:id`
- `DELETE /api/v1/courses/:id`

## auth-service

Owns identity, login, registration, token issuance, and refresh token rotation.

### Endpoints

- `POST /api/v1/auth/register`
- `POST /api/v1/auth/login`
- `POST /api/v1/auth/refresh`
- `GET /api/v1/me`
- `GET /healthz`

## course-service

Owns the course catalog and the full curriculum tree (modules, lessons, materials).

### Endpoints

#### Courses
- `GET /api/v1/courses`
- `GET /api/v1/courses/:id`
- `POST /api/v1/courses`
- `PUT /api/v1/courses/:id`
- `DELETE /api/v1/courses/:id`

#### Modules
- `GET /api/v1/courses/:id/modules`
- `GET /api/v1/courses/:id/modules/:moduleId`
- `POST /api/v1/courses/:id/modules`
- `PUT /api/v1/courses/:id/modules/:moduleId`
- `DELETE /api/v1/courses/:id/modules/:moduleId`

#### Lessons
- `GET /api/v1/modules/:id/lessons`
- `GET /api/v1/modules/:id/lessons/:lessonId`
- `POST /api/v1/modules/:id/lessons`
- `PUT /api/v1/modules/:id/lessons/:lessonId`
- `DELETE /api/v1/modules/:id/lessons/:lessonId`

#### Materials
- `GET /api/v1/lessons/:id/materials`
- `GET /api/v1/lessons/:id/materials/:materialId`
- `POST /api/v1/lessons/:id/materials`
- `PUT /api/v1/lessons/:id/materials/:materialId`
- `DELETE /api/v1/lessons/:id/materials/:materialId`
- `GET /healthz`
- `GET /metrics`

## learning-service

Owns student progress, lesson completion, quizzes, and quiz attempts.

### Endpoints

#### Progress
- `GET /api/v1/progress/:courseId`
- `GET /api/v1/progress/:courseId/completions`
- `POST /api/v1/progress/:courseId/lessons/:lessonId/complete`

#### Quizzes
- `GET /api/v1/courses/:courseId/quizzes`
- `POST /api/v1/courses/:courseId/quizzes`
- `GET /api/v1/quizzes/:quizId`
- `PUT /api/v1/quizzes/:quizId`
- `DELETE /api/v1/quizzes/:quizId`
- `POST /api/v1/quizzes/:quizId/attempts`
- `GET /api/v1/quizzes/:quizId/attempts`

## Future services

- `storage-service`: presigned uploads and file metadata
- `notification-service`: async notifications
- `ai-service`: chat, embeddings, RAG
