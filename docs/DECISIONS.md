# Architectural Decisions

## 1. JWT access tokens, opaque refresh tokens
Access tokens stay stateless and short-lived. Refresh tokens are stored hashed in PostgreSQL for revocation and rotation.

## 2. PostgreSQL-first identity storage
Users and sessions live in PostgreSQL to keep the boundary explicit and operationally simple.

## 3. Clean architecture inside the service
Handlers, services, repositories, models, routes, middleware, and config are separated to keep the codebase maintainable.

## 4. Docker-first local execution
The service must run locally with one compose file and no manual dependency bootstrapping.

## 5. Minimal initial scope
Only the auth slice is implemented now to avoid premature platform complexity.

## 6. Rate limiting deferred
Rate limiting is a good next hardening step, but it is intentionally deferred from this slice to keep the first delivery focused and easy to validate.
