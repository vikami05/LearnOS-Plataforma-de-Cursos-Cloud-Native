# auth-service

## Responsibility
- Register users
- Login users
- Refresh tokens
- Validate access tokens
- Expose health checks

## Endpoints

| Method | Path | Description |
|---|---|---|
| GET | `/healthz` | Checks API and database readiness |
| POST | `/api/v1/auth/register` | Creates a user and returns tokens |
| POST | `/api/v1/auth/login` | Authenticates a user and returns tokens |
| POST | `/api/v1/auth/refresh` | Rotates refresh token and returns a new pair |

## Environment Variables

| Variable | Purpose |
|---|---|
| `APP_NAME` | Service name |
| `APP_ENV` | Runtime mode |
| `HTTP_PORT` | HTTP listener port |
| `DB_HOST` | PostgreSQL host |
| `DB_PORT` | PostgreSQL port |
| `DB_USER` | PostgreSQL user |
| `DB_PASSWORD` | PostgreSQL password |
| `DB_NAME` | PostgreSQL database |
| `DB_SSLMODE` | DB SSL policy |
| `JWT_SECRET` | Signing secret for access tokens |
| `ACCESS_TOKEN_TTL` | Access token lifetime |
| `REFRESH_TOKEN_TTL` | Refresh token lifetime |
| `BCRYPT_COST` | Password hashing cost |
| `ALLOWED_ORIGINS` | CORS allowlist |

## Authentication Flow
1. User registers or logs in.
2. Password is hashed with bcrypt.
3. Access token is signed with JWT.
4. Refresh token is generated randomly and stored hashed.
5. The client stores both tokens.
6. Protected requests send `Authorization: Bearer <access_token>`.
7. When the access token expires, the client calls `/auth/refresh`.
8. The service revokes the old refresh token and issues a new pair.

## RAG / AI Status
Not included in this initial slice.

## Troubleshooting
- If `/healthz` fails, verify PostgreSQL is healthy and credentials match.
- If login fails, confirm the password hash was created with the current bcrypt cost.
- If refresh fails, confirm the refresh token has not expired or been revoked.
