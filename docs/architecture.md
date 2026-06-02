# Architecture Overview

This document describes the high-level architecture of SwadeshiOps, recommended components, and rationale for production deployments.

## Components
- Frontend: React (Vite) — serves UI and communicates with API via REST/WebSockets
- Backend: Go (Gin) — HTTP API, authentication, pipeline orchestration
- Database: PostgreSQL — primary relational store
- Cache/Queue: Redis — job queue and ephemeral cache
- Runners: Docker-based workers for pipeline execution
- Monitoring: Prometheus + Grafana
- Logging: Structured logs (Zerolog) shipped to centralized system (Loki/Cloud)

## Deployment Topology

- Production should run in Kubernetes with the following namespaces:
  - `platform` — core services (API, workers)
  - `data` — stateful services (Postgres, Redis)
  - `monitoring` — Prometheus, Grafana, Loki

Use an ingress controller (NGINX/Contour) and an external load balancer. Store secrets in a secrets manager (Vault/Secrets Manager) and do not commit them to the repo.

## Diagram

```mermaid
graph TD
  User -->|Browser| Ingress
  Ingress --> API[API (Go Gin)]
  API -->|jobs| Redis((Redis))
  API -->|store| Postgres[(Postgres)]
  API --> Workers[Worker Pool]
  Workers --> Docker[Docker Runner]
  Monitoring --> Prometheus
  Logs --> Loki
```

## Design Decisions
- Keep service boundaries clear: API should own business logic; workers execute ephemeral tasks.
- Avoid embedding external SaaS auth providers; prefer internal JWT + pluggable providers.

## References
- Twelve-Factor App, Kubernetes Best Practices
