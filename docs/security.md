# Security Guidelines

This document summarizes security best practices for the project.

## Secrets Management
- Never store secrets in the repo. Use Vault, AWS Secrets Manager, or GitHub Secrets.

## Least Privilege
- Assign minimal permissions to service accounts and IAM roles.

## Container Security
- Use minimal base images (distroless/alpine)
- Run processes as non-root where possible

## Scanning
- Integrate `Trivy`, `Gitleaks`, and `Checkov` into CI to detect vulnerabilities and secret leaks.
