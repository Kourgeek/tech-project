---
id: TASK-001
title: Deploy GitLab via Docker
type: task
status: done
version: 1.0.0
created: 2026-07-26
updated: 2026-07-26
owner: andre
agent: orchestrator
branch: infra/TASK-001-gitlab-setup
gitlab_issue: ""
gitlab_mr: https://github.com/Kourgeek/tech-project/pull/1
related_requirements: []
related_tests:
  - TEST-001
---

# TASK-001 — Deploy GitLab via Docker

## 1. Context

Проекту нужен собственный GitLab для хранения документации, управления задачами и CI/CD пайплайнами.
Начальный этап — локальный GitLab через Docker Compose.

## 2. Goal

Поднять локальный GitLab через Docker Compose с минимальной конфигурацией.

## 3. Scope

### In scope

- Настройка `infra/docker/gitlab/docker-compose.yml`
- Создание скрипта запуска `scripts/gitlab-up.sh`
- Создание документации `docs/gitlab/SETUP.md`
- Создание документа запуска `artifacts/actions/ACTION-001-gitlab-up.md`
- Проверка что контейнер поднимается и доступен

### Out of scope

- Настройка SSL/TLS (на первом этапе HTTP)
- Настройка SMTP для email
- Настройка резервного копирования
- Production-конфигурация

## 4. Acceptance Criteria

- [ ] Docker Compose файл корректен и запускается
- [ ] GitLab доступен по http://localhost:8929
- [ ] Документация по запуску создана
- [ ] Тестовый отчёт создан
- [ ] MR создан и CI прошёл

## 5. Required Agents

- devops

## 6. Required Skills

- dockerfile_generator

## 7. Test Evidence

- [ ] Docker compose config validated
- [ ] Container starts successfully
- [ ] GitLab UI accessible

## 8. Definition of Done

- [ ] MR/PR created
- [ ] CI green
- [ ] Artifact status set to done
