# Course Service

Servicio de dominio para gestionar cursos en la plataforma.

## Responsabilidades

- CRUD de cursos.
- Validar JWT en rutas protegidas.
- Persistir datos en PostgreSQL.
- Mantener logging estructurado con `request_id`.
- Exponer `/healthz` y `/metrics`.
- Correlacionar requests con `request_id`.

## Arquitectura

- `cmd/api`: bootstrap.
- `internal/config`: env vars.
- `internal/database`: conexión PostgreSQL.
- `internal/models`: entidad y requests.
- `internal/repositories`: contrato e implementación Postgres.
- `internal/services`: reglas de negocio.
- `internal/handlers`: HTTP.
- `internal/middleware`: JWT, request id, logging.
- `internal/observability`: métricas Prometheus.
- `internal/routes`: routing.

## Endpoints

### Courses
- `GET /api/v1/courses`
- `GET /api/v1/courses/:id`
- `POST /api/v1/courses`
- `PUT /api/v1/courses/:id`
- `DELETE /api/v1/courses/:id`

### Modules
- `GET /api/v1/courses/:id/modules`
- `GET /api/v1/courses/:id/modules/:moduleId`
- `POST /api/v1/courses/:id/modules`
- `PUT /api/v1/courses/:id/modules/:moduleId`
- `DELETE /api/v1/courses/:id/modules/:moduleId`

### Lessons
- `GET /api/v1/modules/:id/lessons`
- `GET /api/v1/modules/:id/lessons/:lessonId`
- `POST /api/v1/modules/:id/lessons`
- `PUT /api/v1/modules/:id/lessons/:lessonId`
- `DELETE /api/v1/modules/:id/lessons/:lessonId`

### Materials
- `GET /api/v1/lessons/:id/materials`
- `GET /api/v1/lessons/:id/materials/:materialId`
- `POST /api/v1/lessons/:id/materials`
- `PUT /api/v1/lessons/:id/materials/:materialId`
- `DELETE /api/v1/lessons/:id/materials/:materialId`

## Seguridad

- `GET` es público.
- `POST`, `PUT` y `DELETE` requieren JWT y ownership del curso (instructor) o rol admin.
- `student` solo puede leer.
- `instructor` puede crear y gestionar sus propios cursos, módulos, lecciones y materiales.
- `admin` puede crear y gestionar cualquier curso.
- `created_by` define ownership de autoría.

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

## Notas

- No incluye modules, lessons, quizzes ni uploads.
- Mantiene la misma línea simple y consistente de los otros servicios.
