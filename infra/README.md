# Infrastructure

Infrastructure code is separated from application code.

- `docker/` — Docker Compose configurations
- `terraform/` — Terraform IaC modules and environments
- `ansible/` — Ansible playbooks and roles
- `jenkins/` — Jenkins pipeline configurations
- `k8s/` — Kubernetes manifests (base and overlays)
- `monitoring/` — Prometheus, Grafana, Alertmanager configs

## Principle

```
Application code lives in projects/.
Infrastructure code lives in infra/.
```

Project-specific Dockerfiles may exist in `projects/<app>/Dockerfile`,
but environment orchestration stays in `infra/`.
