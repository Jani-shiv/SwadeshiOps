# Runbook

Procedures for common operational events.

## Restart API
1. `kubectl -n platform rollout restart deployment/swadeshiops-api`
2. Monitor pods: `kubectl -n platform get pods -w`
3. Verify health: `/healthz` endpoint

## Restore Postgres from backup
Follow your backup provider instructions. Ensure read-only maintenance window is announced.

## Emergency rollback
1. Identify last known good image tag.
2. `kubectl set image deployment/swadeshiops-api swadeshiops-api=registry/repo:tag`
3. Monitor and revert if issues persist.
