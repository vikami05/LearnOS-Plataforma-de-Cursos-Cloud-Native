# API Gateway

API Gateway liviano en Go + Gin para centralizar el tráfico hacia los microservicios.

## Responsabilidades

- Ser el punto de entrada público hacia los microservicios.
- Proxyear requests hacia `auth-service`.
- Proxyear requests hacia `course-service`.
- Validar JWT antes de enrutar requests protegidas.
- Aplicar rate limiting básico por IP.
- Registrar requests con `slog`.
- Exponer `GET /healthz`.
- Exponer `GET /metrics` para Prometheus.

## Lo que no hace

- No guarda estado.
- No usa base de datos.
- No contiene lógica de negocio.
- No implementa Redis, RabbitMQ, Kubernetes ni tracing.

## Arquitectura

- `cmd/api`: arranque del proceso, carga de config, wiring.
- `internal/config`: variables de entorno.
- `internal/middleware`: JWT, logging y rate limit.
- `internal/proxy`: reverse proxy HTTP.
- `internal/handlers`: healthcheck.
- `internal/routes`: composición de rutas.

## Flujo

1. La request entra al gateway.
2. El middleware de logging agrega `X-Request-Id` si falta.
3. Las rutas públicas de auth van directo al `auth-service`.
4. `GET /api/v1/me` valida JWT y luego proxya a `auth-service`.
5. `GET /api/v1/courses` y `GET /api/v1/courses/:id` van a `course-service` sin auth del gateway.
6. `POST`, `PUT` y `DELETE /api/v1/courses` validan JWT y rate limiting antes de proxyar.
7. Las rutas de módulos, lecciones y materiales siguen el mismo patrón que courses (GET público, mutaciones con JWT).
8. Las rutas de `learning-service` (progreso, quizzes) son proxyadas; las mutaciones requieren JWT.
9. `GET /metrics` expone métricas del gateway para scraping.
10. `GET /healthz` verifica que `auth-service` responda.

## Que valida esta arquitectura

- que el gateway pueda rechazar requests sin JWT antes de tocar el backend;
- que el `Authorization` sobreviva al proxy;
- que `auth-service` siga siendo la fuente de verdad de identidad;
- que el sistema funcione por red interna usando nombres de servicio de Docker Compose;
- que la plataforma quede lista para agregar mas microservicios sin cambiar el borde publico.

## Variables de entorno

- `APP_NAME`
- `APP_ENV`
- `HTTP_PORT`
- `AUTH_SERVICE_URL`
- `JWT_SECRET`
- `RATE_LIMIT_REQUESTS`
- `RATE_LIMIT_WINDOW`
- `REQUEST_TIMEOUT`

## Endpoints

- `GET /healthz`
- `GET /metrics`
- `ANY /api/v1/auth/*`
- `GET /api/v1/me`
- `GET /api/v1/courses`
- `GET /api/v1/courses/:id`
- `POST /api/v1/courses`
- `PUT /api/v1/courses/:id`
- `DELETE /api/v1/courses/:id`
- `GET /api/v1/courses/:id/modules`
- `GET /api/v1/courses/:id/modules/:moduleId`
- `POST /api/v1/courses/:id/modules`
- `PUT /api/v1/courses/:id/modules/:moduleId`
- `DELETE /api/v1/courses/:id/modules/:moduleId`
- `GET /api/v1/modules/:id/lessons`
- `GET /api/v1/modules/:id/lessons/:lessonId`
- `POST /api/v1/modules/:id/lessons`
- `PUT /api/v1/modules/:id/lessons/:lessonId`
- `DELETE /api/v1/modules/:id/lessons/:lessonId`
- `GET /api/v1/lessons/:id/materials`
- `GET /api/v1/lessons/:id/materials/:materialId`
- `POST /api/v1/lessons/:id/materials`
- `PUT /api/v1/lessons/:id/materials/:materialId`
- `DELETE /api/v1/lessons/:id/materials/:materialId`
- `GET /api/v1/progress/:courseId`
- `GET /api/v1/progress/:courseId/completions`
- `POST /api/v1/progress/:courseId/lessons/:lessonId/complete`
- `GET /api/v1/courses/:courseId/quizzes`
- `POST /api/v1/courses/:courseId/quizzes`
- `GET /api/v1/quizzes/:quizId`
- `PUT /api/v1/quizzes/:quizId`
- `DELETE /api/v1/quizzes/:quizId`
- `POST /api/v1/quizzes/:quizId/attempts`
- `GET /api/v1/quizzes/:quizId/attempts`
- `ANY /api/v1/*` protegido por JWT

## Observabilidad

Ver `OBSERVABILITY.md` para logs, métricas y correlación de requests.

## `/api/v1/me`

Este endpoint valida el JWT en el gateway, conserva `Authorization` y proxya a `auth-service`.
`auth-service` vuelve a validar el token y responde el usuario autenticado en JSON.

Respuesta:

```json
{
  "user": {
    "id": "...",
    "email": "...",
    "role": "student"
  }
}
```

## Docker

Build y ejecución vía `docker-compose`.

```bash
docker compose up --build
```

## Decisiones importantes

- El gateway es stateless para facilitar escalado futuro.
- JWT se valida en el borde para evitar tráfico innecesario hacia microservicios.
- Rate limiting en memoria se usa solo como protección básica inicial.
- `auth-service` queda interno; el gateway es el único servicio público.
