---
id: ACTION-001
title: GitLab Docker deployment
type: action
status: done
version: 1.0.0
created: 2026-07-26
updated: 2026-07-26
owner: andre
related_task: TASK-001
---

# ACTION-001 — GitLab Docker deployment

## Action

GitLab поднят через Docker Compose.

## Command

```bash
cd infra/docker/gitlab
docker compose up -d
```

## Result

GitLab доступен на http://localhost:8929

## Follow-up

- [ ] Создать группу workspace
- [ ] Создать проект project-root
- [ ] Настроить Personal Access Token
- [ ] Настроить branch protection
- [ ] Подключить remote к текущему проекту
