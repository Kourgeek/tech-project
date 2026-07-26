# Project Root

SDD (Specification-Driven Development) workspace.

## Structure

- `projects/` — Application services and modules
- `infra/` — Infrastructure as Code (Docker, Terraform, Ansible, K8s)
- `artifacts/` — Versioned development artifacts (tasks, requirements, designs, test reports)
- `docs/` — Documentation (GitLab setup, ADRs, runbooks, API docs)
- `scripts/` — Verification scripts (lint, test, security, docs)
- `.gitlab/` — GitLab CI templates and issue/MR templates
- `.github/` — GitHub CI workflows (optional)
- `.opencode/` — OpenCode agent and skill configurations

## Quick Start

1. Review `SPECIFICATION_SDD.md`
2. Check `STATE.md` for current status
3. Check `artifacts/INDEX.md` for active tasks

## GitLab

Local GitLab can be started with:

```bash
make gitlab-up
```

Available at: http://localhost:8929

## Verification

```bash
make verify  # runs lint, test, security, docs check
```
