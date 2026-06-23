# Esquema del Proyecto — LearnOS

## 1. Mapa de Servicios y Puertos

```
host:3000  ┌─────────────────────────────────────────────────────────────────┐
           │  Next.js 16 (App Router)                                       │
           │  app/page.tsx → /                                              │
           │  app/login/page.tsx → /login                                   │
           │  app/register/page.tsx → /register                             │
           │  app/courses/page.tsx → /courses                               │
           │  app/courses/[id]/page.tsx → /courses/:id                      │
           │  app/courses/[id]/edit/page.tsx → /courses/:id/edit            │
           │  app/courses/[id]/quiz/page.tsx → /courses/:id/quiz            │
           │  app/courses/[id]/progress/page.tsx → /courses/:id/progress    │
           │  app/dashboard/page.tsx → /dashboard                           │
           │                                                                │
           │  lib/api.ts       ← fetch("/api/v1/...")                       │
           │  lib/auth.ts      ← localStorage("auth_session")               │
           │  lib/session-request.ts  ← auto-refresh JWT                    │
           └──────────────────────┬──────────────────────────────────────────┘
                                  │
                           /api/v1/*
                                  │
host:8080  ┌──────────────────────▼──────────────────────────────────────────┐
           │  api-gateway (Go 1.23)                                         │
           │                                                                │
           │  ┌─────────────┐ ┌──────────┐ ┌──────────┐ ┌─────────────┐    │
           │  │ JWT Validate│ │ Rate     │ │ Request  │ │ Proxy       │    │
           │  │ (HMAC-SHA256)│ │ Limit    │ │ ID + Log │ │ httputil.   │    │
           │  │ claims:     │ │ (60/min) │ │          │ │ ReverseProxy│    │
           │  │  user_id    │ │          │ │          │ │             │    │
           │  │  email      │ │          │ │          │ │ routes:     │    │
           │  │  role       │ │          │ │          │ │  /auth/*    │    │
           │  │  first_name │ │          │ │          │ │  /courses/* │    │
           │  │  last_name  │ │          │ │          │ │  /progress/*│    │
           │  └─────────────┘ └──────────┘ └──────────┘ │  /quizzes/* │    │
           │                                             │  /certs/*   │    │
           │  /metrics → Prometheus counter               └─────────────┘    │
           └──────┬──────────────────┬──────────────────────┬────────────────┘
                  │                  │                      │
       ┌──────────┘                  │                      └──────────┐
       ▼                             ▼                                 ▼
host:8081  ┌─────────────────┐  host:8082  ┌─────────────────┐  host:8083
┌──────────┤   auth-service  │  ┌──────────┤ learning-service│
│ Go 1.25  │   Go 1.25      │  │ Go 1.25  │   Go 1.25      │
│          │                │  │          │                │
│ users    │  internal/     │  │ courses  │  internal/     │
│ refresh_ │  services/     │  │ modules  │  services/     │
│ tokens   │  auth_service  │  │ lessons  │  progress_svc  │
│          │  .go           │  │ materials│  .go           │
│ bcrypt   │                │  │          │                │
│ (cost12) │  handlers/     │  │ owner/   │  certgen/      │
│          │  auth_handler  │  │ role     │  certificate.go│
│ JWT HMAC │  .go           │  │ checks   │  (gofpdf)      │
│ 15m/720h │                │  │          │                │
│          │  security/     │  │          │  handlers/     │
│ roles:   │  jwt.go        │  │          │  progress/quiz │
│ student  │  password.go   │  │          │  /certificate  │
│ instr.   │                │  │          │                │
│ admin    │  repositories/ │  │          │  models/       │
│          │  user_repo.go  │  │          │  progress.go   │
│          │  refresh_repo  │  │          │  quiz.go       │
│          │  .go           │  │          │  certificate.go│
│          │                │  │          │                │
│          │  middleware/   │  │          │  minio upload  │
│          │  cors/logging  │  │          │  ollama call   │
└──────────┴────────────────┘  └──────────┴────────────────┘
```

---

## 2. Base de Datos

### 2.1 auth_db

```
┌──────────────────────┐     ┌──────────────────────────┐
│        users         │     │     refresh_tokens       │
├──────────────────────┤     ├──────────────────────────┤
│ id          UUID  PK │────>│ id          UUID  PK     │
│ email       VARCHAR  │     │ user_id     UUID  FK     │
│ password_hash TEXT   │     │ token_hash  TEXT         │
│ role        VARCHAR  │     │ expires_at   TIMESTAMPTZ │
│ first_name  VARCHAR  │     │ created_at   TIMESTAMPTZ │
│ last_name   VARCHAR  │     │ revoked_at   TIMESTAMPTZ │
│ active     BOOLEAN   │     └──────────────────────────┘
│ created_at  TSTZ     │
│ updated_at  TSTZ     │
└──────────────────────┘
```

### 2.2 course_db

```
┌──────────────────────┐     ┌──────────────────────────┐
│       courses        │     │     course_modules        │
├──────────────────────┤     ├──────────────────────────┤
│ id          UUID  PK │────>│ id          UUID  PK     │
│ title       VARCHAR  │     │ course_id   UUID  FK     │
│ description TEXT     │     │ title       VARCHAR      │
│ created_by  UUID     │     │ description TEXT         │
│ cover_key   VARCHAR  │     │ position    INTEGER      │
│ is_published BOOLEAN │     │ created_at  TIMESTAMPTZ  │
│ created_at  TSTZ     │     └────────────┬─────────────┘
│ updated_at  TSTZ     │                  │
└──────────────────────┘                  │
                                          │
                     ┌────────────────────┴─────────────┐
                     │        course_lessons             │
                     ├──────────────────────────────────┤
                     │ id          UUID  PK             │
                     │ module_id   UUID  FK             │
                     │ title       VARCHAR              │
                     │ content     TEXT                 │
                     │ position    INTEGER              │
                     │ created_at  TIMESTAMPTZ          │
                     └────────────┬─────────────────────┘
                                  │
                     ┌────────────┴─────────────────────┐
                     │       lesson_materials            │
                     ├──────────────────────────────────┤
                     │ id          UUID  PK             │
                     │ lesson_id   UUID  FK             │
                     │ title       VARCHAR              │
                     │ type        VARCHAR (video/pdf)  │
                     │ url         TEXT                 │
                     │ position    INTEGER              │
                     │ created_at  TIMESTAMPTZ          │
                     └──────────────────────────────────┘
```

### 2.3 learning_db

```
┌──────────────────────────┐     ┌──────────────────────────┐
│    student_progress      │     │   lesson_completions     │
├──────────────────────────┤     ├──────────────────────────┤
│ id          UUID  PK     │     │ id          UUID  PK     │
│ user_id     UUID         │     │ user_id     UUID         │
│ course_id   UUID         │     │ course_id   UUID         │
│ current_lesson_id UUID   │     │ lesson_id   UUID         │
│ progress_percent FLOAT   │     │ completed_at TSTZ        │
│ is_completed BOOLEAN     │     │ created_at  TIMESTAMPTZ  │
│ completed_at TSTZ        │     └──────────────────────────┘
│ created_at TSTZ          │
│ updated_at TSTZ          │
└──────────────────────────┘

┌──────────────────────────┐     ┌──────────────────────────┐
│        quizzes           │     │     quiz_questions        │
├──────────────────────────┤     ├──────────────────────────┤
│ id          UUID  PK     │────>│ id          UUID  PK     │
│ course_id   UUID         │     │ quiz_id     UUID  FK     │
│ module_id   UUID  ?FK    │     │ question    TEXT         │
│ title       VARCHAR      │     │ question_type VARCHAR    │
│ description TEXT         │     │ position    INTEGER      │
│ passing_score INTEGER    │     │ points      INTEGER      │
│ attempts_allowed INTEGER │     │ created_at  TIMESTAMPTZ  │
│ is_active   BOOLEAN      │     └────────────┬─────────────┘
│ created_at  TIMESTAMPTZ  │                  │
│ updated_at  TIMESTAMPTZ  │                  │
└──────────────────────────┘                  │
                                              │
                     ┌────────────────────────┴──────────┐
                     │        quiz_options                │
                     ├───────────────────────────────────┤
                     │ id          UUID  PK              │
                     │ question_id UUID  FK              │
                     │ option_text TEXT                  │
                     │ is_correct  BOOLEAN               │
                     │ position    INTEGER               │
                     │ created_at  TIMESTAMPTZ           │
                     └───────────────────────────────────┘

┌──────────────────────────┐     ┌──────────────────────────┐
│      quiz_attempts       │     │      certificates         │
├──────────────────────────┤     ├──────────────────────────┤
│ id          UUID  PK     │     │ id          UUID  PK     │
│ user_id     UUID         │     │ user_id     UUID         │
│ quiz_id     UUID  FK     │     │ course_id   UUID         │
│ score       FLOAT        │     │ course_title VARCHAR     │
│ passed      BOOLEAN      │     │ user_name   VARCHAR      │
│ attempt_number INTEGER   │     │ certificate_url TEXT     │
│ started_at  TIMESTAMPTZ  │     │ issued_at   TIMESTAMPTZ  │
│ submitted_at TSTZ        │     │ metadata    JSONB        │
│ created_at  TIMESTAMPTZ  │     │ created_at  TIMESTAMPTZ  │
└──────────────────────────┘     └──────────────────────────┘
```

---

## 3. Frontend — Árbol de Componentes

```
layout.tsx (raíz con <TopBar/> + <AuthForm/>)
│
├─ page.tsx (/) → Landing hero
├─ login/page.tsx → formulario login
├─ register/page.tsx → formulario registro
├─ courses/page.tsx → catálogo con búsqueda + cards
│
├─ courses/[id]/page.tsx → detalle del curso
│   ├─ módulos acordeón → lecciones → materiales (video + PDF)
│   ├─ botón "Completar lección"
│   ├─ barra de progreso
│   ├─ enlace al quiz
│   └─ sección certificado (si completado)
│
├─ courses/[id]/edit/page.tsx → editor para instructores
│   ├─ formulario curso
│   ├─ gestor de módulos (arrastrar/agregar/eliminar)
│   ├─ gestor de lecciones por módulo
│   ├─ gestor de materiales por lección
│   ├─ gestor de quizzes + preguntas
│   └─ botón "Generar preguntas con IA" (Ollama)
│
├─ courses/[id]/quiz/page.tsx → quiz interactivo
│   ├─ preguntas una por una
│   ├─ selector de opciones
│   ├─ resultado + score
│   └─ auto‑emisión de certificado si passed=true
│
├─ courses/[id]/progress/page.tsx → progreso detallado
└─ dashboard/page.tsx → dashboard
    ├─ cards de cursos
    ├─ métricas (cantidad, propios, rol)
    └─ sección "Mis certificados" con descarga
```

---

## 4. Flujo de Datos — Petición Completa

```
Ejemplo: Estudiante completa lección → se refleja en UI

Browser                          Frontend             API Gateway       Learning Service    PostgreSQL
  │                                │                      │                    │                │
  │  click "Completar lección"     │                      │                    │                │
  │───────────────────────────────>│                      │                    │                │
  │                                │                      │                    │                │
  │                                │  POST /api/v1/       │                    │                │
  │                                │  progress/:cid/      │                    │                │
  │                                │  lessons/:lid/       │                    │                │
  │                                │  complete            │                    │                │
  │                                │─────────────────────>│                    │                │
  │                                │                      │                    │                │
  │                                │                      │  valida JWT         │                │
  │                                │                      │  rate limit check   │                │
  │                                │                      │  agrega Request-ID  │                │
  │                                │                      │                    │                │
  │                                │                      │  proxy reverso     │                │
  │                                │                      │───────────────────>│                │
  │                                │                      │                    │                │
  │                                │                      │                    │  INSERT INTO    │
  │                                │                      │                    │  lesson_        │
  │                                │                      │                    │  completions    │
  │                                │                      │                    │────────────────>│
  │                                │                      │                    │                │
  │                                │                      │                    │  <── OK ───────│
  │                                │                      │                    │                │
  │                                │                      │                    │  calcula %      │
  │                                │                      │                    │  upsert progress│
  │                                │                      │                    │────────────────>│
  │                                │                      │                    │                │
  │                                │                      │                    │  <── OK ───────│
  │                                │                      │                    │                │
  │                                │                      │  <── 200 JSON ────│                │
  │                                │                      │                    │                │
  │                                │  <── 200 JSON ──────│                    │                │
  │                                │                      │                    │                │
  │  render actualizado           │                      │                    │                │
  │<──────────────────────────────│                      │                    │                │
```

---

## 5. Flujo del Certificado — Paso a Paso

```
                        ┌─────────────────────────┐
                        │   Curso completado 100%  │
                        │   Quiz aprobado          │
                        └────────────┬────────────┘
                                     │
                   detectado por useEffect en
                   course detail o quiz page
                                     │
                                     ▼
              ┌─────────────────────────────────────┐
              │  POST /certificates/courses/:id     │
              │  (con Bearer token en header)       │
              └────────────────┬────────────────────┘
                               │
                    ┌──────────▼──────────┐
                    │  Learning Service   │
                    │  IssueCertificate   │
                    └──────────┬──────────┘
                               │
          ┌────────────────────┼────────────────────┐
          ▼                    ▼                    ▼
  ┌──────────────┐   ┌────────────────┐   ┌────────────────┐
  │ Verificar    │   │ Obtener nombre │   │ (Opcional)     │
  │ progreso=100%│   │ del curso vía  │   │ Llamar a       │
  │ en postgres  │   │ course-service │   │ Ollama para    │
  │              │   │ Obtener nombre │   │ mensaje de     │
  │              │   │ del user vía   │   │ felicitación   │
  │              │   │ claims JWT     │   │                │
  └───────┬──────┘   └────────┬───────┘   └───────┬────────┘
          └───────────────────┼───────────────────┘
                              ▼
              ┌─────────────────────────────────────┐
              │  Generar PDF con gofpdf             │
              │  ─ Landscape A4 297×210mm           │
              │  ─ Fondo #0D0D0D                    │
              │  ─ Tipografía Times + Helvetica     │
              │  ─ Círculos + bordes + sello        │
              │  ─ Nombre, curso, fecha, ID         │
              └────────────────┬────────────────────┘
                               │
                               ▼
              ┌─────────────────────────────────────┐
              │  Subir PDF a MinIO                  │
              │  Bucket: certificates               │
              │  Path: {userId}/{courseId}.pdf      │
              └────────────────┬────────────────────┘
                               │
                               ▼
              ┌─────────────────────────────────────┐
              │  Guardar registro en PostgreSQL     │
              │  Tabla: certificates                │
              │  (id, user_id, course_id,           │
              │   course_title, user_name,          │
              │   certificate_url, issued_at)       │
              └────────────────┬────────────────────┘
                               │
                               ▼
              ┌─────────────────────────────────────┐
              │  Frontend recibe 201 Created        │
              │  Muestra botón "Descargar"          │
              └────────────────┬────────────────────┘
                               │
                               ▼
              ┌─────────────────────────────────────┐
              │  GET /certificates/courses/:id/     │
              │  download                           │
              │  → Stream del PDF desde MinIO       │
              │  → Content-Type: application/pdf   │
              │  → Blob URL → click → descarga     │
              └─────────────────────────────────────┘
```

---

## 6. Infraestructura Docker

```
Servicios:
┌─────────────────────────────────────────────────────────────────┐
│ docker-compose.yml                                               │
│                                                                   │
│  postgres ──┬── db-migrate ── auth-service                       │
│             ├── course-db-migrate ── course-service               │
│             └── learning-db-migrate ── learning-service ─┬─ minio │
│                                                          └─ ollama│
│                                                                   │
│  api-gateway ─── auth-service                                    │
│              ─── course-service                                   │
│              ─── learning-service                                 │
│                                                                   │
│  frontend ─── api-gateway                                        │
│                                                                   │
│  prometheus ─── api-gateway + auth-service + course-service       │
│               + learning-service                                  │
│  grafana ─── prometheus                                          │
└─────────────────────────────────────────────────────────────────┘

Volúmenes persistentes:
├── auth_postgres_data  → /var/lib/postgresql/data
├── minio_data          → /data
└── ollama_data         → /root/.ollama

Redes:
└── default (bridge)
```

---

## 7. Testing

```
Cypress E2E:
├── cypress/e2e/api-health.cy.ts       → GET /healthz de todos los servicios
├── cypress/e2e/login.cy.ts            → register + login + dashboard
├── cypress/e2e/catalog.cy.ts          → navegación de catálogo
├── cypress/e2e/certificate-flow.cy.ts → flujo completo genérico
└── cypress/e2e/julian-perez-flow.cy.ts→ flujo con usuario nominal + descarga PDF

Go unit tests (auth-service):
└── services/auth-service/internal/
    ├── services/auth_service_test.go   → 4 tests
    ├── services/validation_test.go     → 2 tests
    ├── security/jwt_test.go            → 3 tests
    └── security/password_test.go       → 1 test
```

---

## 8. Archivos Clave por Servicio

```
services/api-gateway/
├── cmd/api/main.go                    → Entry point, registra rutas + proxy
├── internal/config/config.go          → Variables de entorno
├── internal/middleware/jwt.go         → Validación JWT
├── internal/middleware/ratelimit.go   → Token bucket rate limiter
├── internal/proxy/reverse_proxy.go    → Proxy reverso a servicios internos
├── internal/routes/routes.go          → Definición de rutas
└── internal/telemetry/metrics.go      → Contadores Prometheus

services/auth-service/
├── cmd/api/main.go                    → Entry point
├── migrations/001_init.sql            → Schema inicial (users + refresh_tokens)
├── internal/services/auth_service.go  → Register, Login, Refresh
├── internal/security/jwt.go           → Generación/validación JWT
├── internal/security/password.go      → bcrypt hash/compare
└── internal/handlers/auth_handler.go  → Endpoints HTTP

services/course-service/
├── cmd/api/main.go                    → Entry point
├── migrations/002_curriculum.sql      → modules, lessons, materials
├── internal/services/course_service.go→ CRUD con autorización
└── internal/handlers/                 → course_handler + curriculum_handler

services/learning-service/
├── cmd/api/main.go                    → Entry point
├── migrations/003_certificates.sql    → Tabla certificates
├── internal/services/progress_service.go → Progreso, quizzes, certificados, IA
├── internal/certgen/certificate.go    → Generación PDF con gofpdf
├── internal/models/                   → Structs de datos
└── internal/handlers/                 → progress, quiz, certificate handlers

frontend/
├── app/                               → Páginas (App Router)
├── lib/api.ts                         → Cliente API completo
├── lib/auth.ts                        → Gestión de sesión (localStorage)
├── lib/session-request.ts             → Auto-refresh de JWT
├── components/TopBar.tsx              → Barra de navegación
└── cypress/e2e/                       → Tests E2E
```

---

## 9. Configuración de Red

```
Todos los servicios se comunican por Docker DNS (nombre del servicio).

┌─────────────┬────────────┬──────────────────────────────────┐
│ Desde       │ Hacia      │ URL                              │
├─────────────┼────────────┼──────────────────────────────────┤
│ frontend    │ api-gateway│ http://api-gateway:8080          │
│ api-gateway │ auth-svc   │ http://auth-service:8080         │
│ api-gateway │ course-svc │ http://course-service:8081       │
│ api-gateway │ learn-svc  │ http://learning-service:8082     │
│ learn-svc   │ course-svc │ http://course-service:8081       │
│ learn-svc   │ minio      │ minio:9000                       │
│ learn-svc   │ ollama     │ http://ollama:11434              │
└─────────────┴────────────┴──────────────────────────────────┘
```
