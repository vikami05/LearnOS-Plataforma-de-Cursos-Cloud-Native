# Observability

## Goal

Make debugging and monitoring easier without turning the gateway into a heavy platform component.

## What is covered now

- `X-Request-Id` correlation across gateway and `auth-service`.
- Structured logs with `slog`.
- Basic Prometheus metrics from the gateway.
- `/metrics` endpoint for scraping.

## Logs

Every request log includes:

- `request_id`
- `method`
- `path`
- `status`
- `latency_ms`
- `ip`

This lets you follow a single request through the gateway and the backend using the same identifier.

## Metrics

Exposed by the gateway:

- `api_gateway_requests_total`
- `api_gateway_request_duration_seconds`
- `api_gateway_auth_failures_total`
- `api_gateway_rate_limit_hits_total`

### Why these metrics matter

- `requests_total`: traffic volume and status distribution.
- `request_duration_seconds`: latency and slow-request detection.
- `auth_failures_total`: rejected auth attempts.
- `rate_limit_hits_total`: abuse or traffic spikes.

## Why request tracing matters

Request tracing is what lets you reconstruct a request path across services when one call fails.

Even without distributed tracing yet, `request_id` gives you a lightweight version of that visibility:

- one request ID in the gateway log;
- the same request ID in `auth-service` log;
- easier correlation when debugging auth issues or proxy problems.

## Current scope

- No Grafana yet.
- No OpenTelemetry yet.
- No distributed tracing yet.
- No Redis or external metrics store yet.
