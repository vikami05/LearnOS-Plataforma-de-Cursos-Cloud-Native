# Architecture Overview

## Current Scope

Platform foundation with:

- `api-gateway`
- `auth-service`
- `course-service`
- `frontend`

## Runtime Topology

Client -> Next.js frontend -> API Gateway -> domain services -> PostgreSQL

## Key Decisions

- Gateway is the only public backend entrypoint.
- `auth-service` owns identity, login, token issuance, and refresh sessions.
- `course-service` owns course CRUD and course ownership rules.
- Videos are external URLs, not stored in the backend.
- PDFs and images should move to object storage later.
- PostgreSQL is the system of record for transactional data.
- Docker Compose is the local runtime contract.

## Service Boundaries

### api-gateway

- validates JWT on protected routes;
- applies rate limiting;
- proxies requests to internal services;
- exposes `GET /healthz` and `GET /metrics`.

### auth-service

- registration;
- login;
- token refresh;
- current user lookup;
- internal JWT validation middleware.

### course-service

- course CRUD;
- role-based ownership checks;
- public reads for course listing and detail;
- authenticated writes for instructors and admins.

### frontend

- consumes only the gateway;
- renders student and instructor flows;
- never talks to internal services directly.

## Request Flow

1. The user opens the frontend.
2. The frontend calls the API Gateway.
3. The gateway proxies auth requests to `auth-service`.
4. The gateway validates JWT before protected course writes.
5. `course-service` validates business rules and persists data in PostgreSQL.
6. `auth-service` remains the source of truth for identity data.

## Planned Learning Flow

The next service to introduce is `learning-service` for:

- module progression;
- lesson completion;
- quiz attempts;
- completion state;
- unlocking the next lesson or module.

## Health Flow

- `GET /healthz` should be cheap and deterministic.
- each service should report its own readiness.
- the gateway healthcheck can depend on `auth-service` availability.
- service health endpoints should not require authentication.
