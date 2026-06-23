# Learning Service

Servicio de dominio para gestionar progreso de estudiantes, quizzes e intentos.

## Responsabilidades

- Progreso del estudiante por curso.
- Completar lecciones.
- CRUD de quizzes.
- Evaluación de intentos de quiz.
- Persistir datos en PostgreSQL.

## Endpoints

### Progreso
- `GET /api/v1/progress/:courseId`
- `GET /api/v1/progress/:courseId/completions`
- `POST /api/v1/progress/:courseId/lessons/:lessonId/complete`

### Quizzes
- `GET /api/v1/courses/:courseId/quizzes`
- `POST /api/v1/courses/:courseId/quizzes`
- `GET /api/v1/quizzes/:quizId`
- `PUT /api/v1/quizzes/:quizId`
- `DELETE /api/v1/quizzes/:quizId`
- `POST /api/v1/quizzes/:quizId/attempts`
- `GET /api/v1/quizzes/:quizId/attempts`

## Seguridad

- Progreso requiere autenticación (propio usuario).
- Lectura de quizzes es público.
- Creación/actualización/eliminación de quizzes requiere rol instructor o admin.
- Intentos requieren autenticación.

## Variables de entorno

- `APP_NAME`
- `APP_ENV`
- `HTTP_PORT`
- `DB_HOST`
- `DB_PORT`
- `DB_USER`
- `DB_PASSWORD`
- `DB_NAME`
- `DB_SSLMODE`
- `JWT_SECRET`
- `REQUEST_TIMEOUT`

## Docker

```bash
docker compose up --build
```
