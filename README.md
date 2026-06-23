# LearnOS — Plataforma de Cursos Premium

Plataforma cloud‑native de aprendizaje online con microservicios en Go, frontend en Next.js 16, y generación de certificados con fondos por IA.

---

## Stack Tecnológico

| Capa | Tecnología | Versión |
|---|---|---|
| **Frontend** | Next.js (App Router) + React 19 | 16.2.9 |
| **Lenguaje backend** | Go (Gin, pgx, gofpdf) | 1.25 |
| **API Gateway** | Go + reverse proxy | 1.23 |
| **Base de datos** | PostgreSQL | 16 Alpine |
| **Cache / Sesiones** | JWT (HMAC‑SHA256) | v5 |
| **Object Storage** | MinIO (S3‑compatible) | latest |
| **IA local** | Ollama (Llama 3) | latest |
| **Contenedores** | Docker Compose | v3 |
| **Observabilidad** | Prometheus + Grafana | latest |
| **E2E Testing** | Cypress | 15.17 |
| **Lenguaje UI** | Español | — |

---

## Arquitectura

```
┌──────────────────────────────────────────────────────────────────┐
│                        Next.js 16 Frontend                       │
│                  (http://localhost:3000)                          │
│  ┌─────────┐ ┌────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐ │
│  │  Home   │ │ Login  │ │ Register │ │ Courses  │ │Dashboard │ │
│  │  page   │ │  page  │ │   page   │ │  pages   │ │  page    │ │
│  └─────────┘ └────────┘ └──────────┘ └──────────┘ └──────────┘ │
│                  │              │              │                  │
│                  └──────────┬──┴──────┬───────┘                  │
│                             │         │                          │
│                    /api/v1/*  │  (proxy a gateway)               │
└──────────────────────────────┼───────────────────────────────────┘
                               │
                               ▼
┌──────────────────────────────────────────────────────────────────┐
│  API Gateway (Go 1.23) — :8080                                   │
│  ┌─────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌────────┐ │
│  │  JWT    │ │   Rate   │ │ Logging  │ │ Request  │ │Reverse │ │
│  │ Validate│ │  Limit   │ │          │ │    ID    │ │ Proxy  │ │
│  └─────────┘ └──────────┘ └──────────┘ └──────────┘ └────────┘ │
└────────┬──────────────┬─────────────────┬───────────────────────┘
         │              │                 │
         ▼              ▼                 ▼
┌──────────────┐ ┌──────────────┐ ┌──────────────────┐
│ Auth Service │ │Course Service│ │ Learning Service  │
│   Go 1.25    │ │   Go 1.25   │ │    Go 1.25        │
│   :8080      │ │   :8081     │ │    :8082          │
├──────────────┤ ├──────────────┤ ├──────────────────┤
│ Registro     │ │ CRUD Cursos │ │ Progreso estudi. │
│ Login        │ │ Módulos     │ │ Lecciones (complet│
│ Refresh JWT  │ │ Lecciones   │ │ Quizzes + intentos│
│ Perfil       │ │ Materiales  │ │ Preguntas por IA  │
│              │ │             │ │ Certificados PDF  │
└──────┬───────┘ └──────┬──────┘ └──────┬───────────┘
       │                │               │
       └────────────────┼───────────────┘
                        ▼
               ┌──────────────┐
               │  PostgreSQL  │
               │   16 Alpine  │
               │  :5432       │
               ├──────────────┤
               │ auth_db      │
               │ course_db    │
               │ learning_db  │
               └──────────────┘

┌──────────────┐    ┌──────────────┐    ┌──────────────────┐
│    MinIO     │    │    Ollama    │    │ Prometheus +     │
│  S3 storage  │    │   Llama 3   │    │    Grafana       │
│  :9000/9001  │    │  :11434     │    │  :9090 / :3002   │
│              │    │              │    │                  │
│  Certificados│    │ Preguntas AI │    │ Métricas / Dash  │
└──────────────┘    └──────────────┘    └──────────────────┘
```

---

## Servicios

### 1. API Gateway (`:8080`)
Único punto de entrada pública. Valida JWT, rate limiting (60 req/min), agrega Request‑ID, y proxy reverso a los servicios internos. Expone métricas Prometheus en `/metrics`.

### 2. Auth Service (`auth-service`)
Registro, login y refresh de tokens JWT. Contraseñas hasheadas con bcrypt (costo 12). Roles: `student`, `instructor`, `admin`.

**Endpoints:**
- `POST /api/v1/auth/register` — crear cuenta (first_name, last_name, email, password, role)
- `POST /api/v1/auth/login` — iniciar sesión
- `POST /api/v1/auth/refresh` — renovar access token
- `GET /api/v1/me` — datos del usuario autenticado

### 3. Course Service (`course-service`)
CRUD completo de cursos, módulos, lecciones y materiales. Solo instructores/admins pueden escribir; el creador del curso puede editarlo.

**Endpoints principales:**
- `GET /api/v1/courses` — listar cursos
- `POST /api/v1/courses` — crear curso (instructor/admin)
- `GET /api/v1/courses/:id` — detalle del curso
- `PUT /api/v1/courses/:id` — actualizar curso
- `DELETE /api/v1/courses/:id` — eliminar curso
- `GET /api/v1/courses/:id/modules` — módulos de un curso
- `POST /api/v1/courses/:id/modules` — crear módulo
- `GET /api/v1/modules/:id/lessons` — lecciones de un módulo
- `POST /api/v1/modules/:id/lessons` — crear lección
- `GET /api/v1/lessons/:id/materials` — materiales de una lección
- `POST /api/v1/lessons/:id/materials` — crear material

### 4. Learning Service (`learning-service`)
Progreso de estudiantes (porcentaje por curso), completar lecciones, quizzes con intentos, preguntas generadas por IA (Ollama), y certificados en PDF.

**Endpoints principales:**
- `GET /api/v1/progress/:courseId` — progreso del usuario en un curso
- `POST /api/v1/progress/:courseId/lessons/:lessonId/complete` — completar lección
- `GET /api/v1/courses/:courseId/quizzes` — quizzes de un curso
- `POST /api/v1/quizzes` — crear quiz
- `POST /api/v1/quizzes/:id/attempts` — enviar intento de quiz
- `GET /api/v1/quizzes/:id/attempts` — ver intentos
- `GET /api/v1/quizzes/:id/questions` — preguntas de un quiz
- `POST /api/v1/quizzes/:id/ai-questions` — generar preguntas con IA
- `POST /api/v1/certificates/courses/:courseId` — emitir certificado
- `GET /api/v1/certificates` — listar mis certificados
- `GET /api/v1/certificates/courses/:courseId/download` — descargar PDF

---

## Flujo del Certificado

```
1. Estudiante completa todas las lecciones del curso
         │
         ▼
2. Progreso llega a 100% → se desbloquea el quiz
         │
         ▼
3. Estudiante responde quiz (desde frontend o API)
         │
         ▼
4. Learning‑Service evalúa respuestas contra opciones correctas
         │
         ▼
5. Si score ≥ passing_score → intento marcado como passed
         │
         ▼
6. Frontend (course detail o quiz page) detecta que el
   curso está completado → llama a:
   POST /api/v1/certificates/courses/:courseId
         │
         ▼
7. Learning‑Service:
   ├── Verifica que el progreso = 100%
   ├── Obtiene nombre del curso desde course‑service
   ├── Obtiene nombre del estudiante desde claims JWT
   ├── (Opcional) Llama a Ollama para mensaje de felicitación
   ├── Genera PDF con gofpdf (A4 landscape, diseño premium)
   ├── Sube PDF a MinIO bucket "certificates/{userId}/{courseId}.pdf"
   └── Guarda registro en tabla certificates (PostgreSQL)
         │
         ▼
8. Frontend muestra botón "Descargar certificado"
         │
         ▼
9. GET /api/v1/certificates/courses/:courseId/download
   → Stream del PDF desde MinIO al navegador
```

### Formato del PDF

| Elemento | Detalle |
|---|---|
| Tamaño | A4 apaisado (297×210 mm) |
| Fondo | `#0D0D0D` (negro profundo) |
| Acento | `#BFFF00` (verde limón) |
| Tipografía | Times (serif) + Helvetica (sans) |
| Contenido | Círculos concéntricos, nombre del estudiante, curso, fecha, sello "APROBADO", ID único, firma académica |
| Almacenamiento | MinIO → `certificates/{userId}/{courseId}.pdf` |
| Metadata | PostgreSQL → tabla `certificates` con JSONB |

---

## Frontend — Páginas

| Ruta | Descripción |
|---|---|
| `/` | Landing page con CTA |
| `/login` | Inicio de sesión |
| `/register` | Registro de usuario |
| `/courses` | Catálogo de cursos públicos |
| `/courses/[id]` | Detalle del curso (ver módulos/lecciones, completar lecciones, ver progreso, descargar certificado) |
| `/courses/[id]/edit` | Editor completo para instructores (módulos, lecciones, materiales, quizzes, preguntas por IA) |
| `/courses/[id]/quiz` | Tomar quiz interactivo |
| `/courses/[id]/progress` | Panel de progreso |
| `/dashboard` | Dashboard con cursos y certificados |

---

## Infraestructura

```
docker compose up --build -d
```

| Servicio | Puerto Host | Depende de |
|---|---|---|
| postgres | 5432 | — |
| auth-service | — | postgres, db-migrate |
| course-service | — | postgres, course-db-migrate |
| learning-service | — | postgres, learning-db-migrate, minio, ollama |
| api-gateway | 8080 | auth-service, course-service, learning-service |
| frontend | 3000 | api-gateway |
| minio | 9000 / 9001 | — |
| ollama | 11434 | — |
| prometheus | 9090 | api-gateway, auth-service, course-service, learning-service |
| grafana | 3002 | prometheus |

---

## Testing

### E2E (Cypress)
```bash
cd frontend
npx cypress run --browser electron
```

| Test | Descripción |
|---|---|
| `login.cy.ts` | Registro, login, dashboard |
| `catalog.cy.ts` | Navegación del catálogo |
| `api-health.cy.ts` | Health checks de backend |
| `certificate-flow.cy.ts` | Flujo completo: register → lessons → quiz → certificate |
| `julian-perez-flow.cy.ts` | Mismo flujo con usuario "Julian Perez", descarga PDF |

### Unit tests (auth-service)
```bash
cd services/auth-service
go test ./... -v
```

---

## Variables de Entorno

Ver `.env.example` para todas las variables. Principales:

| Variable | Default | Descripción |
|---|---|---|
| `JWT_SECRET` | `change-me-...` | Secreto HMAC para JWT |
| `DB_NAME` | `auth_db` | Nombre DB autenticación |
| `COURSE_DB_NAME` | `course_db` | Nombre DB cursos |
| `LEARNING_DB_NAME` | `learning_db` | Nombre DB aprendizaje |
| `MINIO_ENDPOINT` | `minio:9000` | Endpoint MinIO |
| `OLLAMA_URL` | `http://ollama:11434` | URL Ollama |
| `REQUEST_TIMEOUT` | `5s` | Timeout gateway |

---

## Funcionalidades Clave Agregadas

- ✅ **Certificados PDF** con diseño premium, fondo oscuro y acento verde limón
- ✅ **Descarga directa** desde frontend y dashboard
- ✅ **Auto‑emisión** al aprobar el quiz o completar el curso
- ✅ **Nombre real del estudiante** extraído del JWT (first_name + last_name)
- ✅ **Almacenamiento en MinIO** con bucket dedicado `certificates`
- ✅ **Preguntas generadas por IA** (Ollama + Llama 3)
- ✅ **Mensaje de felicitación** personalizado por IA en el certificado
- ✅ **E2E coverage** completo con Cypress
- ✅ **Métricas Prometheus** en gateway + learning-service
- ✅ **Rate limiting** (60 req/min por IP)
- ✅ **Diseño responsive** con tema oscuro

---

## Roadmap

| Fase | Estado |
|---|---|
| Autenticación JWT + roles | ✅ |
| CRUD cursos / módulos / lecciones | ✅ |
| Progreso estudiante + quizzes | ✅ |
| Certificados PDF + MinIO | ✅ |
| Preguntas por IA (Ollama) | ✅ |
| E2E testing (Cypress) | ✅ |
| Observabilidad (Prometheus + Grafana) | ✅ |
| Videos embebidos (YouTube) | ✅ |
| Kubernetes / escalado horizontal | ⏳ |
| Notificaciones por email | 📅 |
| Pagos / suscripciones | 📅 |
