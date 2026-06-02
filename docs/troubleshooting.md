# Troubleshooting

Common issues and troubleshooting steps.

## Backend fails to start
- Check `APP_SECRET`, `DB_*` and `REDIS_*` env variables.
- Inspect logs: `docker compose logs api` or Kubernetes pods: `kubectl logs -n platform <pod>`.
- Confirm database migrations applied.

## Worker jobs stuck
- Confirm `redis` connectivity and queue length.
- Verify worker logs for errors and restart count.

## Frontend 500 errors
- Confirm API base URL and CORS settings.

## Database connection errors
- Verify network, credentials, and SSL settings.
