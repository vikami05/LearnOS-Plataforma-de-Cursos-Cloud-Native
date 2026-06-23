# Frontend

Frontend simple en Next.js para consumir el API Gateway.

## Stack

- Next.js
- React
- TypeScript
- CSS simple

## Rutas

- `/`
- `/login`
- `/register`
- `/dashboard`
- `/courses`

## Flujo

1. El usuario inicia sesión o se registra.
2. El frontend guarda el `access_token` en `localStorage`.
3. Las requests protegidas van al gateway.
4. El gateway valida JWT y proxya a `auth-service` o `course-service`.

## Roles

- `student`: lectura de cursos.
- `instructor`: puede crear y gestionar sus cursos.
- `admin`: puede gestionar cualquier curso.

## Variables de entorno

- `NEXT_PUBLIC_API_BASE_URL`

## Arranque

```bash
npm install
npm run dev
```
