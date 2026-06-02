# Deployment Guide

This document provides recommended deployment steps for staging and production environments.

## Prerequisites
- Kubernetes cluster (EKS/GKE/AKS or managed k8s)
- Persistent storage for Postgres
- Redis (managed or statefulset)
- Container registry (Docker Hub, GHCR, ECR)

## Recommended steps
1. Build and push container images for `api` and `web` to your registry.
2. Install `cert-manager` and an ingress controller for TLS.
3. Deploy Postgres as a managed service or StatefulSet with backups enabled.
4. Deploy Redis with persistence and replicas.
5. Deploy `api` as Deployment with resource requests/limits, probes, HPA.
6. Deploy `worker` as Deployment/Job with concurrency controls.
7. Configure ServiceAccount and RBAC with least privilege.
8. Set up monitoring and alerting.

## Local development notes

- The frontend development server uses Vite which defaults to port `5173`.
	If that port is already in use, Vite will pick the next available port
	(for example `5174`). When running locally, ensure `CORS_ORIGINS` includes
	the ports you might use (see `.env.example`). The Vite dev server proxies
	`/api` to `http://localhost:8080` by default in `vite.config.ts`.

## Helm Charts / Manifests
Prefer creating Helm charts to parameterize values per environment. Provide values for:
- image.repository
- image.tag
- resources
- replicaCount
- postgres/redis connection details via secrets
