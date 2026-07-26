Ниже — готовая единая спецификация. Сохраните её в корень текущего проекта как:

```bash
./SPECIFICATION_SDD.md
```

Дальше все пути, если не указано иное, считаются относительно корня, из которого запущена LLM.

---

# SDD SPECIFICATION — Software Design Description / Specification-Driven Development

**Файл:** `./SPECIFICATION_SDD.md`  
**Версия:** `1.0.0`  
**Дата:** `2026-07-26`  
**Статус:** `Active`  
**Владелец:** `andre`  
**Назначение:** единая обязательная спецификация для LLM, агентов, разработчиков и инфраструктуры.

---

## 0. Правило обязательного использования спецификации

Любая работа LLM, агента, человека, CI/CD или скрипта в этом проекте начинается с этой спецификации.

### 0.1. Mandatory startup protocol

Перед любым действием LLM обязана прочитать только минимально необходимый контекст:

```text
1. ./SPECIFICATION_SDD.md
2. ./STATE.md
3. ./PROJECT_MAP.md
4. ./artifacts/INDEX.md
5. Артефакт текущей задачи, если он указан в STATE.md
6. Только тот агентский файл и skill-файл, который нужен для текущего шага
```

Запрещено загружать все файлы агентов и скиллов подряд. Это сделано для экономии токенов.

### 0.2. Если спецификация отсутствует

Если LLM обнаруживает, что файла `./SPECIFICATION_SDD.md` нет, она обязана:

1. Создать `./SPECIFICATION_SDD.md` на основе текущего шаблона.
2. Создать базовые файлы:
   - `./STATE.md`
   - `./PROJECT_MAP.md`
   - `./artifacts/INDEX.md`
3. Зафиксировать это в GitLab/GitHub отдельной веткой:

```bash
git checkout -b chore/init-sdd-specification
```

4. Открыть MR/PR и применить только после прохождения проверок.

### 0.3. Токен-сберегающий принцип

LLM должна следовать правилу:

```text
Read only what is required for the current task.
Load by trigger, not by full library.
Prefer indexes, summaries, artifacts, and structured state over full source reading.
```

---

## 1. Цель документа

Эта спецификация описывает:

1. Правила программирования в парадигме SDD / Specification-Driven Development.
2. Архитектуру рабочего пространства проекта.
3. Использование агентов из:

```text
C:\Users\andre\.config\opencode\agents
```

4. Использование скиллов из:

```text
C:\Users\andre\.config\opencode\skills
```

5. Безопасную работу с GitHub/GitLab.
6. Обязательное создание новой ветки для любой фичи, задачи, исправления или инфраструктурного изменения.
7. Запрет применения изменений до прохождения тестовых кейсов.
8. Универсальную модульную структуру папок.
9. Правила версионирования артефактов.
10. Правила документирования технических изменений в локальном GitLab.
11. Инструкции для экономии токенов LLM.

---

## 2. Область применения

Спецификация распространяется на:

- разработку новых фич;
- исправление багов;
- рефакторинг;
- архитектурные изменения;
- инфраструктурные изменения;
- Docker, Jenkins, Terraform, Ansible, Kubernetes, monitoring;
- тестирование;
- документацию;
- релизы;
- работу LLM и мультиагентной системы.

Все изменения выполняются только внутри текущего корня проекта:

```text
PROJECT_ROOT = .
```

То есть корень — это папка, из которой запущена LLM-сессия.

---

## 3. Термины и сокращения

| Термин | Значение |
|---|---|
| SDD | Software Design Description / Specification-Driven Development |
| LLM | Языковая модель, выполняющая задачи разработки |
| Agent | Автономная роль: analyst, developer, tester, devops, github, orchestrator, techwriter |
| Skill | Атомарная способность агента |
| Artifact | Markdown-документ, фиксирующий задачу, требование, решение, тест, план, отчёт |
| MR | Merge Request в GitLab |
| PR | Pull Request в GitHub |
| IaC | Infrastructure as Code |
| CI/CD | Continuous Integration / Continuous Delivery |
| PROJECT_ROOT | Корень текущего проекта, из которого запущена LLM |
| GLOBAL_AGENTS_DIR | Глобальная папка агентов OpenCode |
| GLOBAL_SKILLS_DIR | Глобальная папка скиллов OpenCode |

---

## 4. Обязательные переменные окружения и типовые пути

### 4.1. Глобальные пути агентов и скиллов

| Переменная | Путь | Назначение |
|---|---:|---|
| `GLOBAL_AGENTS_DIR` | `C:\Users\andre\.config\opencode\agents` | Глобальная библиотека агентов |
| `GLOBAL_SKILLS_DIR` | `C:\Users\andre\.config\opencode\skills` | Глобальная библиотека скиллов |

Эти каталоги используются как read-only библиотека.

### 4.2. Проектные пути

| Переменная / путь | Назначение |
|---|---|
| `./SPECIFICATION_SDD.md` | Главная спецификация |
| `./STATE.md` | Текущее состояние работы |
| `./PROJECT_MAP.md` | Карта проекта и модулей |
| `./.opencode/agents/` | Проектные переопределения агентов |
| `./.opencode/skills/` | Проектные переопределения скиллов |
| `./projects/` | Папка проектов и сервисов |
| `./infra/` | Инфраструктурный код |
| `./artifacts/` | Версионируемые артефакты разработки |
| `./tmp/` | Временные файлы, не версионируются |
| `./docs/` | Документация |
| `./docs/gitlab/` | Инструкции и правила работы с локальным GitLab |
| `./docs/adr/` | Architecture Decision Records |
| `./docs/runbooks/` | Эксплуатационные runbook |
| `./.gitlab/` | GitLab-шаблоны и CI-фрагменты |
| `./.github/` | GitHub-шаблоны и workflows, если используется GitHub |
| `./scripts/` | Служебные скрипты |
| `./tests/` | Сквозные и интеграционные тесты уровня workspace |

### 4.3. Приоритет путей

Если существует проектный файл и глобальный файл с одинаковым именем, приоритет имеет проектный:

```text
./.opencode/agents/<agent>.agent.md
./.opencode/skills/<skill>.skill.md
```

Если проектного файла нет, используется глобальный:

```text
C:\Users\andre\.config\opencode\agents\<agent>.agent.md
C:\Users\andre\.config\opencode\skills\<skill>.skill.md
```

---

## 5. Универсальная структура папок проекта

Корневая структура должна быть следующей:

```text
.
├── SPECIFICATION_SDD.md
├── STATE.md
├── PROJECT_MAP.md
├── CHANGELOG.md
├── README.md
├── Makefile
├── .gitignore
│
├── .opencode/
│   ├── agents/
│   │   └── README.md
│   ├── skills/
│   │   └── README.md
│   ├── instructions.md
│   └── config.yaml
│
├── projects/
│   ├── README.md
│   └── <project-or-service-name>/
│       ├── PROJECT.md
│       ├── module.yaml
│       ├── README.md
│       ├── src/
│       ├── tests/
│       ├── docs/
│       ├── openapi/
│       ├── db/
│       ├── scripts/
│       └── artifacts/
│
├── infra/
│   ├── README.md
│   ├── docker/
│   │   ├── docker-compose.yml
│   │   ├── gitlab/
│   │   ├── postgres/
│   │   ├── redis/
│   │   └── monitoring/
│   ├── jenkins/
│   │   ├── Jenkinsfile
│   │   └── jobs/
│   ├── terraform/
│   │   ├── modules/
│   │   ├── environments/
│   │   └── state/
│   ├── ansible/
│   │   ├── inventories/
│   │   ├── playbooks/
│   │   ├── roles/
│   │   └── group_vars/
│   ├── k8s/
│   │   ├── base/
│   │   └── overlays/
│   └── monitoring/
│       ├── prometheus/
│       ├── grafana/
│       └── alertmanager/
│
├── artifacts/
│   ├── INDEX.md
│   ├── tasks/
│   ├── requirements/
│   ├── design/
│   ├── test-reports/
│   ├── reviews/
│   ├── infra-plans/
│   ├── decisions/
│   ├── releases/
│   └── actions/
│
├── tmp/
│   ├── README.md
│   ├── scratch/
│   ├── cache/
│   ├── logs/
│   └── generated/
│
├── docs/
│   ├── README.md
│   ├── gitlab/
│   │   ├── SETUP.md
│   │   ├── WORKFLOW.md
│   │   └── CI_VARIABLES.md
│   ├── adr/
│   ├── runbooks/
│   ├── api/
│   └── architecture/
│
├── scripts/
│   ├── verify.sh
│   ├── test.sh
│   ├── lint.sh
│   ├── security-scan.sh
│   └── docs-check.sh
│
├── .gitlab/
│   ├── issue_templates/
│   │   ├── task.md
│   │   ├── bug.md
│   │   └── infrastructure.md
│   ├── merge_request_templates/
│   │   └── default.md
│   └── ci/
│       ├── lint.gitlab-ci.yml
│       ├── test.gitlab-ci.yml
│       ├── security.gitlab-ci.yml
│       ├── docker.gitlab-ci.yml
│       ├── terraform.gitlab-ci.yml
│       └── docs.gitlab-ci.yml
│
└── .github/
    ├── PULL_REQUEST_TEMPLATE.md
    └── workflows/
        ├── ci.yml
        └── docs.yml
```

---

## 6. Назначение ключевых папок

### 6.1. `projects/`

Содержит прикладные проекты, сервисы, модули, приложения.

Каждый проект — отдельный модуль.

Пример:

```text
projects/auth-service/
projects/billing-service/
projects/frontend/
projects/data-pipeline/
```

Каждый проект обязан иметь:

```text
PROJECT.md
module.yaml
README.md
src/
tests/
docs/
```

### 6.2. `infra/`

Содержит инфраструктурный код.

Инфраструктура отделена от прикладных проектов.

Принцип:

```text
Application code lives in projects/.
Infrastructure code lives in infra/.
```

### 6.3. `artifacts/`

Содержит версионируемые артефакты разработки.

Все важные промежуточные и итоговые документы сохраняются сюда в Markdown.

Примеры:

```text
artifacts/tasks/TASK-001-auth-login.md
artifacts/requirements/REQ-001-auth-requirements.md
artifacts/design/DES-001-auth-architecture.md
artifacts/test-reports/TEST-001-auth-unit-report.md
artifacts/infra-plans/INFRA-001-terraform-plan.md
artifacts/decisions/ADR-001-jwt-auth.md
artifacts/releases/REL-001-v1.0.0.md
```

### 6.4. `tmp/`

Содержит временные файлы.

Эта папка не предназначена для долгосрочного хранения.

Пример:

```text
tmp/scratch/
tmp/cache/
tmp/logs/
tmp/generated/
```

Папка `tmp/` игнорируется Git, кроме служебных `README.md` и `.gitkeep`.

Если временное действие должно остаться в истории, из него формируется краткий артефакт:

```text
artifacts/actions/ACTION-YYYYMMDD-NNN-short-description.md
```

---

## 7. Правила модульности и расширяемости

### 7.1. Архитектурные принципы

1. **Module-first**  
   Любой проект или инфраструктурный компонент оформляется как модуль.

2. **Contract-first**  
   У каждого модуля, агента, скилла, API и артефакта есть явный контракт.

3. **Separation of concerns**  
   Приложение — в `projects/`, инфраструктура — в `infra/`, документы — в `docs/`, артефакты — в `artifacts/`, временные файлы — в `tmp/`.

4. **Extensibility**  
   Новый агент, скилл, проект или инфраструктурный модуль добавляется без изменения ядра спецификации.

5. **Replaceability**  
   GitHub и GitLab рассматриваются как заменяемые SCM-адаптеры.

6. **Reproducibility**  
   Любое окружение должно подниматься из кода и документации.

7. **Traceability**  
   Каждое изменение связано с задачей, артефактом, веткой, MR/PR и тестами.

---

## 8. Модель модуля

Каждый проект в `projects/<name>/` имеет файл `module.yaml`.

### 8.1. Шаблон `projects/<project>/module.yaml`

```yaml
module:
  name: auth-service
  type: service
  language: typescript
  runtime: nodejs
  version: 0.1.0
  status: active

paths:
  source: src
  tests: tests
  docs: docs
  openapi: openapi
  artifacts: artifacts

commands:
  install: npm ci
  lint: npm run lint
  typecheck: npm run typecheck
  test_unit: npm run test:unit
  test_integration: npm run test:integration
  test_e2e: npm run test:e2e
  build: npm run build
  security: npm audit --production
  docs: npm run docs:check

quality_gates:
  unit_coverage_line: 80
  unit_coverage_branch: 70
  unit_coverage_function: 85
  no_critical_security_findings: true
  openapi_valid: true
  build_passes: true

dependencies:
  runtime:
    - fastify
    - prisma
    - ioredis
  infra:
    - postgresql
    - redis

owners:
  - andre
```

### 8.2. Инфраструктурный модуль

Для инфраструктурных модулей используется аналогичный подход.

Пример:

```text
infra/terraform/modules/ecs-service/module.yaml
infra/ansible/roles/nginx/module.yaml
infra/docker/gitlab/module.yaml
```

---

## 9. Реестр агентов

Глобальный каталог агентов:

```text
C:\Users\andre\.config\opencode\agents
```

Проектный каталог переопределений:

```text
./.opencode/agents
```

### 9.1. Доступные агенты

| Agent | Файл | Роль | Когда используется |
|---|---:|---|---|
| Orchestrator | `C:\Users\andre\.config\opencode\agents\orchestrator.agent.md` | Координатор задач | Любая составная задача |
| Analyst | `C:\Users\andre\.config\opencode\agents\analyst.agent.md` | Аналитик требований | Новые требования, ТЗ, gap analysis |
| Developer | `C:\Users\andre\.config\opencode\agents\developer.agent.md` | Разработчик / архитектор | Код, архитектура, API, рефакторинг |
| Tester | `C:\Users\andre\.config\opencode\agents\tester.agent.md` | QA / тестирование | Тест-кейсы, автотесты, отчёты |
| DevOps | `C:\Users\andre\.config\opencode\agents\devops.agent.md` | Инфраструктура и деплой | Docker, Jenkins, Terraform, Ansible, monitoring |
| GitHub | `C:\Users\andre\.config\opencode\agents\github.agent.md` | SCM / release management | Ветки, PR, release, CI config |
| Technical Writer | `C:\Users\andre\.config\opencode\agents\techwriter.agent.md` | Технический писатель | API docs, architecture docs, changelog, runbooks |

### 9.2. Ограничения агентов

| Agent | Разрешено | Запрещено |
|---|---|---|
| Orchestrator | Маршрутизация, декомпозиция, контроль | Писать код, менять требования |
| Analyst | Требования, ТЗ, критерии приёмки | Принимать архитектурные решения |
| Developer | Код, архитектура, API | Менять требования без эскалации |
| Tester | Тесты, дефекты, вердикт | Исправлять код |
| DevOps | IaC, CI/CD, контейнеры, мониторинг | Ручные изменения на проде |
| GitHub | Ветки, PR/MR, releases | Менять бизнес-логику |
| Technical Writer | Документация | Изменять код без developer review |

---

## 10. Реестр скиллов

Глобальный каталог скиллов:

```text
C:\Users\andre\.config\opencode\skills
```

Проектный каталог переопределений:

```text
./.opencode/skills
```

### 10.1. Analyst skills

| Skill | ID | Файл | Назначение |
|---|---:|---:|---|
| requirement_elicitation | SKL-ANL-001 | `C:\Users\andre\.config\opencode\skills\requirement_elicitation.skill.md` | Сбор и формализация требований |
| tz_template_generator | SKL-ANL-002 | `C:\Users\andre\.config\opencode\skills\tz_template_generator.skill.md` | Генерация ТЗ |
| gap_analysis | SKL-ANL-003 | `C:\Users\andre\.config\opencode\skills\gap_analysis.skill.md` | Анализ пробелов |
| use_case_modeling | SKL-ANL-004 | `C:\Users\andre\.config\opencode\skills\use_case_modeling.skill.md` | Use Case моделирование |
| acceptance_criteria_writer | SKL-ANL-005 | `C:\Users\andre\.config\opencode\skills\acceptance_criteria_writer.skill.md` | Критерии приёмки |
| traceability_matrix_builder | SKL-ANL-006 | `C:\Users\andre\.config\opencode\skills\traceability_matrix_builder.skill.md` | Матрица трассировки |

### 10.2. Developer skills

| Skill | ID | Файл | Назначение |
|---|---:|---:|---|
| architecture_designer | SKL-DEV-001 | `C:\Users\andre\.config\opencode\skills\architecture_designer.skill.md` | Проектирование архитектуры |
| code_generator | SKL-DEV-002 | `C:\Users\andre\.config\opencode\skills\code_generator.skill.md` | Генерация кода |
| code_reviewer | SKL-DEV-003 | `C:\Users\andre\.config\opencode\skills\code_reviewer.skill.md` | Code review |
| api_designer | SKL-DEV-004 | `C:\Users\andre\.config\opencode\skills\api_designer.skill.md` | OpenAPI / API design |
| refactoring_engine | SKL-DEV-005 | `C:\Users\andre\.config\opencode\skills\refactoring_engine.skill.md` | Рефакторинг |
| security_scanner | SKL-DEV-006 | `C:\Users\andre\.config\opencode\skills\security_scanner.skill.md` | Безопасность кода |

### 10.3. Tester skills

| Skill | ID | Файл | Назначение |
|---|---:|---:|---|
| test_case_generator | SKL-TST-001 | `C:\Users\andre\.config\opencode\skills\test_case_generator.skill.md` | Генерация тест-кейсов |
| unit_test_writer | SKL-TST-002 | `C:\Users\andre\.config\opencode\skills\unit_test_writer.skill.md` | Unit-тесты |
| e2e_test_writer | SKL-TST-003 | `C:\Users\andre\.config\opencode\skills\e2e_test_writer.skill.md` | E2E-тесты |
| coverage_analyzer | SKL-TST-004 | `C:\Users\andre\.config\opencode\skills\coverage_analyzer.skill.md` | Анализ покрытия |
| load_test_generator | SKL-TST-005 | `C:\Users\andre\.config\opencode\skills\load_test_generator.skill.md` | Нагрузочные тесты |
| defect_reporter | SKL-TST-006 | `C:\Users\andre\.config\opencode\skills\defect_reporter.skill.md` | Отчёты о дефектах |

### 10.4. DevOps skills

| Skill | ID | Файл | Назначение |
|---|---:|---:|---|
| dockerfile_generator | SKL-OPS-001 | `C:\Users\andre\.config\opencode\skills\dockerfile_generator.skill.md` | Dockerfile |
| jenkinsfile_writer | SKL-OPS-002 | `C:\Users\andre\.config\opencode\skills\jenkinsfile_writer.skill.md` | Jenkins pipeline |
| terraform_module_builder | SKL-OPS-003 | `C:\Users\andre\.config\opencode\skills\terraform_module_builder.skill.md` | Terraform modules |
| ansible_playbook_writer | SKL-OPS-004 | `C:\Users\andre\.config\opencode\skills\ansible_playbook_writer.skill.md` | Ansible playbooks |
| monitoring_configurator | SKL-OPS-005 | `C:\Users\andre\.config\opencode\skills\monitoring_configurator.skill.md` | Prometheus/Grafana monitoring |

### 10.5. Technical Writer skills

| Skill | ID | Файл | Назначение |
|---|---:|---:|---|
| api_documentation_generator | SKL-DOC-001 | `C:\Users\andre\.config\opencode\skills\api_documentation_generator.skill.md` | API documentation |
| architecture_documentation_generator | SKL-DOC-002 | `C:\Users\andre\.config\opencode\skills\architecture_documentation_generator.skill.md` | Architecture documentation |
| release_notes_generator | SKL-DOC-003 | `C:\Users\andre\.config\opencode\skills\release_notes_generator.skill.md` | Release notes |
| runbook_writer | SKL-DOC-004 | `C:\Users\andre\.config\opencode\skills\runbook_writer.skill.md` | Runbooks |
| changelog_generator | SKL-DOC-005 | `C:\Users\andre\.config\opencode\skills\changelog_generator.skill.md` | CHANGELOG |

---

## 11. Маршрутизация задач для экономии токенов

LLM не должна читать все файлы. Используются только нужные агент и скиллы.

### 11.1. Таблица маршрутизации

| Тип задачи | Основной агент | Обязательные скиллы | Дополнительные скиллы |
|---|---|---|---|
| Новая фича | Orchestrator → Analyst → Developer → Tester → GitHub | requirement_elicitation, acceptance_criteria_writer, test_case_generator, unit_test_writer | architecture_designer, api_designer, e2e_test_writer |
| Новое ТЗ | Analyst | requirement_elicitation, tz_template_generator, gap_analysis, traceability_matrix_builder | use_case_modeling |
| Архитектура | Developer | architecture_designer | security_scanner, api_designer |
| Код | Developer | code_generator, code_reviewer | refactoring_engine, security_scanner |
| API | Developer | api_designer | api_documentation_generator |
| Тесты | Tester | test_case_generator, unit_test_writer | e2e_test_writer, coverage_analyzer, load_test_generator |
| Баг | Tester → Developer → Tester | defect_reporter, unit_test_writer | code_reviewer |
| Docker | DevOps | dockerfile_generator | monitoring_configurator |
| Jenkins | DevOps | jenkinsfile_writer | dockerfile_generator |
| Terraform | DevOps | terraform_module_builder | monitoring_configurator |
| Ansible | DevOps | ansible_playbook_writer | monitoring_configurator |
| Monitoring | DevOps | monitoring_configurator | runbook_writer |
| Документация | Technical Writer | api_documentation_generator, architecture_documentation_generator | changelog_generator, runbook_writer |
| Release | GitHub → Technical Writer | release_manager, changelog_generator | release_notes_generator |

---

## 12. Обязательный GitLab/GitHub workflow

### 12.1. Главный принцип

Запрещено вносить изменения напрямую в `main`.

Любая задача выполняется только в отдельной ветке.

```text
No direct commits to main.
Feature/task branch is mandatory.
Merge only after tests pass.
```

### 12.2. Типы веток

| Тип | Шаблон | Пример |
|---|---|---|
| Feature | `feature/<TASK-ID>-<short-slug>` | `feature/TASK-001-auth-login` |
| Bugfix | `bugfix/<BUG-ID>-<short-slug>` | `bugfix/BUG-014-token-refresh` |
| Hotfix | `hotfix/<BUG-ID>-<short-slug>` | `hotfix/BUG-021-login-500` |
| Infrastructure | `infra/<TASK-ID>-<short-slug>` | `infra/TASK-007-terraform-ecs` |
| Docs | `docs/<TASK-ID>-<short-slug>` | `docs/TASK-009-api-docs` |
| Chore | `chore/<TASK-ID>-<short-slug>` | `chore/TASK-002-init-spec` |

### 12.3. Обязательный процесс для любой задачи

```text
1. Создать артефакт задачи в artifacts/tasks/
2. Обновить STATE.md
3. Создать ветку
4. Выполнить изменения
5. Сгенерировать или обновить тесты
6. Прогнать локальные проверки
7. Зафиксировать тестовый отчёт
8. Закоммитить изменения
9. Открыть MR/PR
10. Дождаться прохождения CI
11. Получить review
12. Merge только после зелёного pipeline
13. Обновить артефакт задачи в статус done
```

### 12.4. Команды Git

Создание задачи и ветки:

```bash
git checkout main
git pull origin main
git checkout -b feature/TASK-001-auth-login
```

Коммиты должны использовать Conventional Commits:

```bash
git add .
git commit -m "feat(auth): add JWT login endpoint"
git commit -m "test(auth): add unit tests for JwtService"
git commit -m "docs(auth): update API documentation"
```

Push:

```bash
git push -u origin feature/TASK-001-auth-login
```

---

## 13. Запрет применения изменений без тестов

Изменения считаются применёнными только если:

1. Создан MR/PR.
2. CI pipeline имеет статус `passed`.
3. Unit-тесты пройдены.
4. Интеграционные тесты пройдены, если они требуются.
5. E2E-тесты пройдены, если задача затрагивает пользовательский сценарий.
6. Security scan не содержит critical/high уязвимостей.
7. Coverage соответствует порогам модуля.
8. Документация обновлена.
9. MR/PR одобрен.
10. Изменения влиты в `main`.

### 13.1. Quality gates

| Проверка | Минимальное требование |
|---|---:|
| Build | pass |
| Lint | pass |
| Type check | pass |
| Unit tests | pass |
| Line coverage | >= 80% |
| Branch coverage | >= 70% |
| Function coverage | >= 85% |
| Security scan | 0 critical |
| High security findings | only with approved risk acceptance |
| OpenAPI validation | pass, если есть API |
| Terraform plan | pass, без destructive без approval |
| Docker build | pass |
| Docs check | pass |

### 13.2. Если тесты не прошли

Запрещено:

- мержить;
- деплоить;
- помечать задачу как `done`;
- удалять артефакты или тестовые отчёты.

Необходимо:

1. Создать или обновить дефект:

```text
artifacts/test-reports/TEST-<ID>-<slug>.md
```

2. Вернуть задачу в `in_progress` или `blocked`.
3. Исправить проблему в той же ветке.
4. Повторно прогнать тесты.

---

## 14. Модель артефактов

Все значимые результаты работы фиксируются как Markdown-артефакты.

### 14.1. Типы артефактов

| Тип | Папка | Пример |
|---|---|---|
| Задача | `artifacts/tasks/` | `TASK-001-auth-login.md` |
| Требование | `artifacts/requirements/` | `REQ-001-auth-requirements.md` |
| Дизайн | `artifacts/design/` | `DES-001-auth-architecture.md` |
| Тестовый отчёт | `artifacts/test-reports/` | `TEST-001-auth-unit-report.md` |
| Review | `artifacts/reviews/` | `REVIEW-001-auth-code-review.md` |
| Инфраструктурный план | `artifacts/infra-plans/` | `INFRA-001-terraform-plan.md` |
| Решение | `artifacts/decisions/` | `ADR-001-jwt-auth.md` |
| Релиз | `artifacts/releases/` | `REL-001-v1.0.0.md` |
| Действие | `artifacts/actions/` | `ACTION-20260726-001-local-env-up.md` |

### 14.2. Статусы артефактов

| Статус | Значение |
|---|---|
| `todo` | Требуется выполнить |
| `in_progress` | В работе |
| `blocked` | Заблокировано |
| `review` | Ожидает проверки |
| `done` | Выполнено |
| `rejected` | Отклонено |
| `archived` | Архив |

### 14.3. Обязательный frontmatter артефакта

```markdown
---
id: TASK-001
title: Auth login endpoint
type: task
status: in_progress
version: 0.2.0
created: 2026-07-26
updated: 2026-07-26
owner: andre
agent: orchestrator
branch: feature/TASK-001-auth-login
gitlab_issue: ""
gitlab_mr: ""
related_requirements:
  - REQ-001
related_tests:
  - TEST-001
---
```

### 14.4. Версионирование артефактов

Артефакты версионируются двумя способами:

1. Через Git history.
2. Через поле `version` в frontmatter.

Используется semantic versioning:

```text
MAJOR.MINOR.PATCH
```

Пример:

```text
0.1.0 — draft
0.2.0 — added acceptance criteria
1.0.0 — approved
```

---

## 15. Индекс артефактов

Файл:

```text
./artifacts/INDEX.md
```

Он обязателен.

LLM читает его для понимания активных задач.

### 15.1. Шаблон `artifacts/INDEX.md`

```markdown
# Artifacts Index

## Active

| ID | Type | Title | Status | Version | Branch | Updated |
|---|---|---|---:|---:|---|---|
| TASK-001 | task | Auth login endpoint | in_progress | 0.2.0 | feature/TASK-001-auth-login | 2026-07-26 |
| TEST-001 | test-report | Auth unit tests | todo | 0.1.0 | feature/TASK-001-auth-login | 2026-07-26 |

## Done

| ID | Type | Title | Status | Version | Merged | Updated |
|---|---|---|---:|---:|---|---|

## Blocked

| ID | Type | Title | Status | Reason | Updated |
|---|---|---|---:|---|---|
```

---

## 16. Шаблон артефакта задачи

Файл:

```text
artifacts/tasks/TASK-XXX-short-slug.md
```

```markdown
---
id: TASK-XXX
title: Short task title
type: task
status: todo
version: 0.1.0
created: YYYY-MM-DD
updated: YYYY-MM-DD
owner: andre
agent: orchestrator
branch: feature/TASK-XXX-short-slug
gitlab_issue: ""
gitlab_mr: ""
related_requirements: []
related_tests: []
---

# TASK-XXX — Short task title

## 1. Context

Описать контекст задачи.

## 2. Goal

Что должно быть достигнуто.

## 3. Scope

### In scope

- ...

### Out of scope

- ...

## 4. Acceptance Criteria

- [ ] Критерий 1
- [ ] Критерий 2
- [ ] Критерий 3

## 5. Required Agents

- orchestrator
- analyst
- developer
- tester

## 6. Required Skills

- requirement_elicitation
- code_generator
- unit_test_writer

## 7. Test Evidence

- [ ] Unit tests passed
- [ ] Integration tests passed
- [ ] Security scan passed
- [ ] Docs updated

## 8. Definition of Done

- [ ] MR/PR created
- [ ] CI green
- [ ] Review approved
- [ ] Artifact status set to done
```

---

## 17. Шаблон тестового отчёта

Файл:

```text
artifacts/test-reports/TEST-XXX-short-slug.md
```

```markdown
---
id: TEST-XXX
title: Test report for TASK-XXX
type: test-report
status: todo
version: 0.1.0
created: YYYY-MM-DD
updated: YYYY-MM-DD
task: TASK-XXX
branch: feature/TASK-XXX-short-slug
tester: tester
---

# TEST-XXX — Test report

## Summary

Краткий итог.

## Test Scope

- unit
- integration
- e2e
- security

## Results

| Suite | Status | Passed | Failed | Skipped | Duration |
|---|---:|---:|---:|---:|---:|
| unit | pending | 0 | 0 | 0 | 0s |
| integration | pending | 0 | 0 | 0 | 0s |
| e2e | pending | 0 | 0 | 0 | 0s |

## Coverage

| Metric | Value | Threshold | Status |
|---|---:|---:|---|
| line | 0% | 80% | fail |
| branch | 0% | 70% | fail |
| function | 0% | 85% | fail |

## Defects

| ID | Severity | Summary | Status |
|---|---|---|---|

## Verdict

- [ ] GO
- [ ] NO GO
- [ ] CONDITIONAL
```

---

## 18. STATE.md — текущее состояние проекта

Файл:

```text
./STATE.md
```

Это оперативный файл для LLM.

### 18.1. Шаблон

```markdown
# Project State

## Current Task

- ID: TASK-001
- Title: Auth login endpoint
- Status: in_progress
- Branch: feature/TASK-001-auth-login
- Artifact: artifacts/tasks/TASK-001-auth-login.md

## Next Actions

1. Run unit tests
2. Create test report
3. Open MR

## Active Branch

feature/TASK-001-auth-login

## Last Updated

2026-07-26
```

### 18.2. Правило обновления

`STATE.md` обновляется:

- при начале задачи;
- при смене статуса;
- при создании MR/PR;
- при блокировке;
- при завершении задачи.

---

## 19. PROJECT_MAP.md — карта проекта

Файл:

```text
./PROJECT_MAP.md
```

Назначение: быстро дать LLM понимание структуры без чтения всех файлов.

### 19.1. Шаблон

```markdown
# Project Map

## Root

- `SPECIFICATION_SDD.md` — mandatory specification
- `STATE.md` — current state
- `artifacts/INDEX.md` — artifact registry

## Projects

| Project | Path | Type | Status | Module file |
|---|---|---|---|---|
| auth-service | projects/auth-service | service | active | projects/auth-service/module.yaml |

## Infrastructure

| Module | Path | Type | Status |
|---|---|---|---|
| gitlab | infra/docker/gitlab | docker | active |
| terraform-ecs | infra/terraform/modules/ecs-service | terraform | draft |

## Documentation

| Doc | Path | Status |
|---|---|---|
| GitLab setup | docs/gitlab/SETUP.md | active |
| GitLab workflow | docs/gitlab/WORKFLOW.md | active |
```

---

## 20. Локальный GitLab

Все технические изменения должны быть задокументированы в локальном GitLab.

Основная документация хранится здесь:

```text
docs/gitlab/SETUP.md
docs/gitlab/WORKFLOW.md
docs/gitlab/CI_VARIABLES.md
```

---

## 21. Инструкция по локальному GitLab

### 21.1. Рекомендуемый локальный запуск GitLab через Docker

Создать файл:

```text
infra/docker/gitlab/docker-compose.yml
```

Содержимое:

```yaml
services:
  gitlab:
    image: gitlab/gitlab-ce:latest
    container_name: gitlab
    hostname: gitlab.local
    restart: unless-stopped
    environment:
      GITLAB_OMNIBUS_CONFIG: |
        external_url 'http://gitlab.local:8929'
        gitlab_rails['gitlab_shell_ssh_port'] = 8922
        gitlab_rails['initial_root_password'] = 'ChangeMeStrongPassword123!'
    ports:
      - "8929:8929"
      - "8922:22"
    volumes:
      - ./data/config:/etc/gitlab
      - ./data/logs:/var/log/gitlab
      - ./data/data:/var/opt/gitlab
    shm_size: '256m'
```

Запуск:

```bash
cd infra/docker/gitlab
docker compose up -d
```

GitLab будет доступен по адресу:

```text
http://localhost:8929
```

или, если настроен hosts:

```text
http://gitlab.local:8929
```

### 21.2. Добавить в hosts

Для Windows:

```text
C:\Windows\System32\drivers\etc\hosts
```

Добавить:

```text
127.0.0.1 gitlab.local
```

### 21.3. Первоначальная настройка

1. Открыть:

```text
http://gitlab.local:8929
```

2. Войти как:

```text
root
```

3. Сменить пароль root.
4. Создать группу:

```text
workspace
```

5. Создать проект:

```text
project-root
```

или имя текущего проекта.

6. Создать Personal Access Token:

```text
User Settings → Access Tokens
```

Scopes:

```text
api
read_repository
write_repository
```

7. Сохранить токен в безопасное место.
8. Не коммитить токен в Git.

---

## 22. Подключение текущего проекта к локальному GitLab

В корне проекта:

```bash
git init
git add .
git commit -m "chore: initialize project workspace"
```

Добавить remote:

```bash
git remote add origin http://gitlab.local/workspace/project-root.git
```

Push:

```bash
git push -u origin main
```

Если основная ветка называется `master`, переименовать:

```bash
git branch -M main
git push -u origin main
```

---

## 23. Правила работы с GitLab

### 23.1. Обязательные сущности

Для каждой задачи создаётся:

1. Issue в GitLab.
2. Ветка.
3. Артефакт задачи.
4. Merge Request.
5. Тестовый отчёт.
6. Запись в `CHANGELOG.md`, если изменение пользовательское или технически значимое.

### 23.2. Issue naming

```text
[TASK-001] Auth login endpoint
[BUG-014] Token refresh race condition
[INFRA-007] Add Terraform ECS module
[DOCS-009] Generate API documentation
```

### 23.3. Labels

| Label | Значение |
|---|---|
| `type:feature` | Новая функция |
| `type:bug` | Дефект |
| `type:infra` | Инфраструктура |
| `type:docs` | Документация |
| `type:test` | Тесты |
| `priority:high` | Высокий приоритет |
| `status:todo` | Требуется выполнить |
| `status:in-progress` | В работе |
| `status:review` | На проверке |
| `status:done` | Выполнено |
| `status:blocked` | Заблокировано |

### 23.4. Merge Request rules

MR обязан содержать:

```markdown
## Summary

Что сделано.

## Related Task

- Artifact: artifacts/tasks/TASK-001-auth-login.md
- Issue: #1

## Changes

- ...

## Test Evidence

- [ ] Unit tests passed
- [ ] Integration tests passed
- [ ] Security scan passed
- [ ] Coverage thresholds met
- [ ] Documentation updated

## Rollback

Как откатить.

## Screenshots / Logs / Reports

Ссылки на артефакты.
```

---

## 24. GitLab CI

Корневой файл:

```text
.gitlab-ci.yml
```

Минимальный шаблон:

```yaml
stages:
  - lint
  - test
  - build
  - security
  - docs

include:
  - local: .gitlab/ci/lint.gitlab-ci.yml
  - local: .gitlab/ci/test.gitlab-ci.yml
  - local: .gitlab/ci/security.gitlab-ci.yml
  - local: .gitlab/ci/docker.gitlab-ci.yml
  - local: .gitlab/ci/docs.gitlab-ci.yml

workflow:
  rules:
    - if: '$CI_PIPELINE_SOURCE == "merge_request_event"'
    - if: '$CI_COMMIT_BRANCH == "main"'
```

### 24.1. Пример `.gitlab/ci/test.gitlab-ci.yml`

```yaml
test:unit:
  stage: test
  image: node:20-alpine
  script:
    - npm ci
    - npm run test:unit -- --coverage
  coverage: '/Lines\s*:\s*(\d+\.\d+)%/'
  artifacts:
    when: always
    paths:
      - coverage/
    expire_in: 7 days
```

### 24.2. Пример `.gitlab/ci/security.gitlab-ci.yml`

```yaml
security:audit:
  stage: security
  image: node:20-alpine
  script:
    - npm audit --production
  allow_failure: false
```

---

## 25. Branch protection в GitLab

В GitLab настроить:

```text
Settings → Repository → Protected branches
```

Для ветки `main`:

| Параметр | Значение |
|---|---|
| Allowed to push | No one |
| Allowed to merge | Maintainers |
| Merge checks | Pipeline must succeed |
| Require approval | Yes, минимум 1 |

Дополнительно рекомендуется:

- запретить force push;
- запретить удаление `main`;
- требовать resolved discussions перед merge;
- требовать успешный CI.

---

## 26. Документирование технических изменений

Любое техническое изменение должно быть задокументировано.

### 26.1. Что считается техническим изменением

- изменение кода;
- изменение API;
- изменение архитектуры;
- изменение инфраструктуры;
- изменение CI/CD;
- изменение конфигурации;
- изменение мониторинга;
- изменение секретов или переменных окружения;
- изменение тестовой стратегии;
- изменение процессов.

### 26.2. Где фиксируется

| Изменение | Где документировать |
|---|---|
| Задача | `artifacts/tasks/` + GitLab Issue |
| Требование | `artifacts/requirements/` |
| Архитектурное решение | `docs/adr/` + `artifacts/decisions/` |
| API | `projects/<project>/openapi/` + `docs/api/` |
| Инфраструктура | `infra/` + `artifacts/infra-plans/` |
| Тесты | `artifacts/test-reports/` |
| Runbook | `docs/runbooks/` |
| Release | `CHANGELOG.md` + `artifacts/releases/` |
| MR | GitLab Merge Request |

### 26.3. ADR

Для архитектурных решений создаётся файл:

```text
docs/adr/ADR-NNN-title.md
```

Шаблон:

```markdown
# ADR-NNN: Title

## Status

Proposed | Accepted | Deprecated | Superseded

## Context

Почему потребовалось решение.

## Decision

Какое решение принято.

## Consequences

Плюсы, минусы, риски.

## Alternatives

Какие альтернативы рассматривались.

## Related

- TASK-XXX
- MR !XXX
```

---

## 27. Инструкция по безопасной работе LLM

LLM обязана соблюдать следующие правила.

### 27.1. Запрещено

1. Коммитить напрямую в `main`.
2. Мержить без зелёного CI.
3. Удалять артефакты без явного указания.
4. Изменять глобальные файлы агентов и скиллов из текущего проекта без отдельной задачи.
5. Коммитить секреты.
6. Применять destructive Terraform-изменения без approval.
7. Деплоить в production без подтверждения.
8. Генерировать код без тестов.
9. Закрывать задачу без тестового отчёта.
10. Читать все файлы проекта, если это не требуется.

### 27.2. Разрешено

1. Создавать ветки.
2. Создавать артефакты.
3. Генерировать код в ветке.
4. Генерировать тесты.
5. Обновлять документацию.
6. Открывать MR/PR.
7. Анализировать ошибки.
8. Предлагать архитектурные решения.
9. Обновлять `STATE.md` и `PROJECT_MAP.md`.

### 27.3. Обязательный порядок для LLM

```text
1. Прочитать SPECIFICATION_SDD.md
2. Прочитать STATE.md
3. Прочитать artifacts/INDEX.md
4. Найти или создать артефакт задачи
5. Определить тип задачи
6. Выбрать агента и скиллы по таблице маршрутизации
7. Создать ветку
8. Выполнить изменения
9. Создать тесты
10. Прогнать проверки
11. Создать тестовый отчёт
12. Открыть MR/PR
13. Обновить STATE.md
14. Дождаться CI и review
```

---

## 28. Экономия токенов

### 28.1. Правила загрузки контекста

| Ситуация | Что читать |
|---|---|
| Начало сессии | `SPECIFICATION_SDD.md`, `STATE.md`, `PROJECT_MAP.md`, `artifacts/INDEX.md` |
| Конкретная задача | Только артефакт задачи |
| Аналитика | Только analyst agent + нужные ANL skills |
| Разработка | Только developer agent + нужные DEV skills |
| Тесты | Только tester agent + нужные TST skills |
| Инфраструктура | Только devops agent + нужные OPS skills |
| Документация | Только techwriter agent + нужные DOC skills |
| Git operations | Только github agent |

### 28.2. Запрещено

- загружать все скиллы;
- загружать всех агентов;
- читать весь `projects/` без необходимости;
- читать всю `infra/` без необходимости;
- вставлять большие логи целиком;
- дублировать содержимое артефактов в ответах.

### 28.3. Рекомендуемый формат ответа LLM

```markdown
## Task

TASK-001

## Selected Agent

developer

## Selected Skills

- code_generator
- unit_test_writer

## Actions

1. ...
2. ...

## Files to change

- projects/auth-service/src/auth/jwt_service.ts
- projects/auth-service/tests/unit/jwt_service.test.ts

## Required tests

- valid token generation
- invalid token verification
- empty token handling

## Next command

npm run test:unit
```

---

## 29. Bootstrap для агентов

Чтобы спецификация всегда использовалась, каждый проектный агент должен содержать блок:

```markdown
## Mandatory Project Specification

Before executing any action:

1. Read `./SPECIFICATION_SDD.md`.
2. Read `./STATE.md`.
3. Read `./PROJECT_MAP.md`.
4. Read `./artifacts/INDEX.md`.
5. Use only the skills required for the current task.
6. Do not load unrelated agents, skills, or source files.
7. Do not modify `main` directly.
8. Do not merge without passed tests.
```

Рекомендуется создать:

```text
./.opencode/instructions.md
```

С содержимым:

```markdown
# OpenCode Project Instructions

This project is governed by `./SPECIFICATION_SDD.md`.

Every LLM session must start by reading:

- ./SPECIFICATION_SDD.md
- ./STATE.md
- ./PROJECT_MAP.md
- ./artifacts/INDEX.md

All changes must be made in a dedicated Git branch.
All changes must pass tests before merge.
All technical changes must be documented in GitLab and project artifacts.
```

---

## 30. Временные файлы и действия

### 30.1. Папка `tmp/`

Используется для:

- черновиков;
- кэша;
- сгенерированных промежуточных файлов;
- логов;
- временных выгрузок.

Правило:

```text
tmp/ is not a source of truth.
```

### 30.2. `.gitignore` для `tmp/`

В корневом `.gitignore` указать:

```gitignore
tmp/*
!tmp/README.md
!tmp/.gitkeep

**/node_modules/
**/coverage/
**/.env
**/.env.*
**/*.log
```

### 30.3. Когда временное действие становится артефактом

Если временное действие влияет на проект, решение или диагностику, нужно создать артефакт:

```text
artifacts/actions/ACTION-YYYYMMDD-NNN-short-description.md
```

Шаблон:

```markdown
---
id: ACTION-20260726-001
title: Local GitLab startup
type: action
status: done
version: 1.0.0
created: 2026-07-26
updated: 2026-07-26
owner: andre
related_task: TASK-002
---

# ACTION-20260726-001 — Local GitLab startup

## Action

Запущен локальный GitLab через Docker Compose.

## Command

```bash
cd infra/docker/gitlab
docker compose up -d
```

## Result

GitLab доступен на http://localhost:8929

## Follow-up

- [ ] Создать проект
- [ ] Настроить branch protection
- [ ] Подключить remote
```

---

## 31. Проекты и инфраструктура: разделение ответственности

### 31.1. Проекты

В `projects/` находятся бизнес- и прикладные модули.

Пример:

```text
projects/auth-service/
projects/billing-service/
projects/admin-frontend/
```

Каждый проект содержит:

```text
PROJECT.md
module.yaml
src/
tests/
docs/
openapi/
```

### 31.2. Инфраструктура

В `infra/` находится всё, что обеспечивает работу проектов:

```text
infra/docker/
infra/terraform/
infra/ansible/
infra/jenkins/
infra/k8s/
infra/monitoring/
```

### 31.3. Запрет смешивания

Запрещено:

- хранить Terraform внутри `projects/<app>/src`;
- хранить Docker Compose для всего окружения внутри одного приложения;
- хранить Ansible secrets внутри проекта;
- хранить инфраструктурные пайплайны вперемешку с бизнес-кодом.

Исключение:

- проектный `Dockerfile` может находиться в проекте:

```text
projects/auth-service/Dockerfile
```

Но окружение и инфраструктура — в `infra/`.

---

## 32. Типовой жизненный цикл фичи

Пример: задача `TASK-001 Auth login endpoint`.

### 32.1. Шаг 1. Создание артефакта

```text
artifacts/tasks/TASK-001-auth-login.md
```

Статус:

```yaml
status: todo
```

### 32.2. Шаг 2. Обновление STATE.md

```markdown
## Current Task

- ID: TASK-001
- Status: in_progress
- Branch: feature/TASK-001-auth-login
```

### 32.3. Шаг 3. Создание ветки

```bash
git checkout -b feature/TASK-001-auth-login
```

### 32.4. Шаг 4. Аналитика

Agent:

```text
analyst
```

Skills:

```text
requirement_elicitation
acceptance_criteria_writer
gap_analysis
```

Результат:

```text
artifacts/requirements/REQ-001-auth-requirements.md
```

### 32.5. Шаг 5. Разработка

Agent:

```text
developer
```

Skills:

```text
architecture_designer
api_designer
code_generator
```

Результат:

```text
projects/auth-service/src/...
projects/auth-service/openapi/auth.yaml
artifacts/design/DES-001-auth-architecture.md
```

### 32.6. Шаг 6. Тестирование

Agent:

```text
tester
```

Skills:

```text
test_case_generator
unit_test_writer
coverage_analyzer
```

Результат:

```text
projects/auth-service/tests/...
artifacts/test-reports/TEST-001-auth-unit-report.md
```

### 32.7. Шаг 7. MR

```bash
git push -u origin feature/TASK-001-auth-login
```

Создать MR в GitLab.

### 32.8. Шаг 8. Merge

Merge возможен только если:

```text
CI = passed
tests = passed
review = approved
docs = updated
artifact = updated
```

### 32.9. Шаг 9. Закрытие

Обновить:

```text
artifacts/tasks/TASK-001-auth-login.md
artifacts/INDEX.md
STATE.md
CHANGELOG.md
```

Статус задачи:

```yaml
status: done
```

---

## 33. Definition of Done

Задача считается завершённой, если:

- [ ] Создан артефакт задачи.
- [ ] Создана отдельная ветка.
- [ ] Изменения выполнены только в этой ветке.
- [ ] Написаны или обновлены тесты.
- [ ] Тесты пройдены.
- [ ] Покрытие не ниже порогов.
- [ ] Security scan не содержит critical.
- [ ] Документация обновлена.
- [ ] MR/PR создан.
- [ ] CI зелёный.
- [ ] Review получен.
- [ ] MR/PR влит в `main`.
- [ ] Артефакт задачи имеет статус `done`.
- [ ] `STATE.md` обновлён.
- [ ] `artifacts/INDEX.md` обновлён.
- [ ] `CHANGELOG.md` обновлён, если нужно.

---

## 34. Требования к GitLab Issues и MR

### 34.1. Issue template

Файл:

```text
.gitlab/issue_templates/task.md
```

```markdown
## Task ID

TASK-XXX

## Summary

Краткое описание.

## Business Value

Зачем это нужно.

## Acceptance Criteria

- [ ] ...

## Related Artifacts

- artifacts/tasks/TASK-XXX.md

## Labels

/type:feature
/status:todo
```

### 34.2. MR template

Файл:

```text
.gitlab/merge_request_templates/default.md
```

```markdown
## Summary

Что сделано.

## Related Task

- Artifact: artifacts/tasks/TASK-XXX.md
- Issue: #XXX

## Type

- [ ] Feature
- [ ] Bugfix
- [ ] Infrastructure
- [ ] Documentation
- [ ] Refactoring

## Test Evidence

- [ ] Unit tests passed
- [ ] Integration tests passed
- [ ] E2E tests passed
- [ ] Security scan passed
- [ ] Coverage thresholds met

## Documentation

- [ ] README updated
- [ ] API docs updated
- [ ] Runbook updated
- [ ] ADR created

## Rollback Plan

Описать откат.
```

---

## 35. Минимальный Makefile

Файл:

```text
Makefile
```

```makefile
.PHONY: help verify lint test security docs gitlab-up gitlab-down

help:
	@echo "Available commands:"
	@echo "  make verify       - run lint, tests, security, docs check"
	@echo "  make lint         - run lint"
	@echo "  make test         - run tests"
	@echo "  make security     - run security scan"
	@echo "  make docs         - check docs"
	@echo "  make gitlab-up    - start local GitLab"
	@echo "  make gitlab-down  - stop local GitLab"

verify: lint test security docs

lint:
	./scripts/lint.sh

test:
	./scripts/test.sh

security:
	./scripts/security-scan.sh

docs:
	./scripts/docs-check.sh

gitlab-up:
	cd infra/docker/gitlab && docker compose up -d

gitlab-down:
	cd infra/docker/gitlab && docker compose down
```

---

## 36. Скрипты проверок

Каждый скрипт должен быть идемпотентным и возвращать ненулевой код при ошибке.

### 36.1. `scripts/verify.sh`

```bash
#!/usr/bin/env bash
set -euo pipefail

./scripts/lint.sh
./scripts/test.sh
./scripts/security-scan.sh
./scripts/docs-check.sh
```

### 36.2. `scripts/test.sh`

Для конкретного проекта команда берётся из `module.yaml`.

Универсальный fallback:

```bash
#!/usr/bin/env bash
set -euo pipefail

if [ -f package.json ]; then
  npm ci
  npm run test --if-present
else
  echo "No test runner detected"
fi
```

---

## 37. Расширение системы

### 37.1. Добавить новый проект

```bash
mkdir -p projects/new-service/src
mkdir -p projects/new-service/tests
mkdir -p projects/new-service/docs
touch projects/new-service/PROJECT.md
touch projects/new-service/module.yaml
touch projects/new-service/README.md
```

Обновить:

```text
PROJECT_MAP.md
```

### 37.2. Добавить новый инфраструктурный модуль

```bash
mkdir -p infra/terraform/modules/new-module
touch infra/terraform/modules/new-module/main.tf
touch infra/terraform/modules/new-module/variables.tf
touch infra/terraform/modules/new-module/outputs.tf
touch infra/terraform/modules/new-module/README.md
touch infra/terraform/modules/new-module/module.yaml
```

### 37.3. Добавить новый skill

Проектный skill:

```text
./.opencode/skills/new_skill.skill.md
```

Глобальный skill:

```text
C:\Users\andre\.config\opencode\skills\new_skill.skill.md
```

Skill должен содержать:

```markdown
# Skill: new_skill

## Metadata

- ID:
- Version:
- Owner Agent:
- Shared:

## Interface

input:
output:

## Quality Gates

## Examples

## Error Handling
```

### 37.4. Добавить нового агента

Проектный агент:

```text
./.opencode/agents/new_agent.agent.md
```

Агент должен содержать:

```markdown
# New Agent

## Identity

## Responsibilities

## Input Contract

## Output Contract

## Decision Logic

## Skills Required

## Error Handling
```

---

## 38. Правила именования

### 38.1. Файлы

Использовать kebab-case или snake_case последовательно.

Рекомендуется:

```text
TASK-001-auth-login.md
REQ-001-auth-requirements.md
ADR-001-jwt-auth.md
TEST-001-auth-unit-report.md
```

### 38.2. Код

Использовать стандарт языка:

| Язык | Стиль |
|---|---|
| TypeScript | camelCase для переменных, PascalCase для классов |
| Python | snake_case для функций, PascalCase для классов |
| Terraform | snake_case |
| Ansible | snake_case |
| Dockerfile | UPPER_CASE для ARG/ENV |

### 38.3. Git commits

```text
feat(scope): message
fix(scope): message
test(scope): message
docs(scope): message
chore(scope): message
infra(scope): message
```

---

## 39. Безопасность

### 39.1. Секреты

Запрещено хранить в Git:

```text
passwords
api tokens
private keys
terraform secrets
ansible vault passwords
database credentials
JWT secrets
```

Использовать:

- GitLab CI variables;
- HashiCorp Vault;
- Ansible Vault;
- `.env.local`, исключённый из Git.

### 39.2. Обязательные проверки

| Проверка | Инструмент |
|---|---|
| Dependency audit | npm audit / pip-audit / trivy |
| Secret scanning | gitleaks / GitLab secret detection |
| SAST | GitLab SAST / semgrep |
| Container scan | trivy |
| Terraform scan | checkov / tfsec |

### 39.3. Минимальные требования

- нет critical vulnerabilities;
- нет hardcoded secrets;
- нет открытых admin endpoints без auth;
- нет SQL injection;
- нет небезопасной десериализации;
- нет незащищённых токенов.

---

## 40. Тестовая стратегия

### 40.1. Пирамида тестов

```text
70% unit
20% integration
10% e2e
```

### 40.2. Обязательные тесты для фичи

| Тип | Когда обязателен |
|---|---|
| Unit | Всегда |
| Integration | Если есть взаимодействие с БД, Redis, внешним API |
| E2E | Если затронут пользовательский сценарий |
| Load | Если есть NFR по производительности |
| Security | Если есть auth, secrets, input validation, external access |

### 40.3. Тестовые артефакты

Для каждой задачи создаётся минимум один тестовый отчёт:

```text
artifacts/test-reports/TEST-XXX-short-slug.md
```

---

## 41. Документация проекта

### 41.1. Обязательные документы

| Документ | Путь |
|---|---|
| Specification | `./SPECIFICATION_SDD.md` |
| State | `./STATE.md` |
| Project map | `./PROJECT_MAP.md` |
| Changelog | `./CHANGELOG.md` |
| GitLab setup | `docs/gitlab/SETUP.md` |
| GitLab workflow | `docs/gitlab/WORKFLOW.md` |
| ADR | `docs/adr/` |
| Runbooks | `docs/runbooks/` |
| API docs | `docs/api/` или `projects/<project>/docs/api/` |
| Architecture docs | `docs/architecture/` |

### 41.2. Правило обновления

Если изменение затрагивает поведение системы, документация обновляется в том же MR/PR.

MR без обновлённой документации не мержится.

---

## 42. Инструкция для LLM: стандартный ответ

При получении задачи LLM должна отвечать по шаблону:

```markdown
## 1. Task

TASK-ID или краткое описание.

## 2. Specification Check

- SPECIFICATION_SDD.md: read
- STATE.md: read
- PROJECT_MAP.md: read
- artifacts/INDEX.md: read

## 3. Selected Agents

- orchestrator
- developer
- tester

## 4. Selected Skills

- code_generator
- unit_test_writer

## 5. Proposed Branch

feature/TASK-XXX-short-slug

## 6. Files To Change

- path/to/file

## 7. Tests Required

- unit test 1
- unit test 2

## 8. Documentation Required

- README
- API docs
- CHANGELOG

## 9. Risks

- ...

## 10. Next Action

Создать ветку и артефакт задачи.
```

---

## 43. Acceptance criteria самой спецификации

Спецификация считается корректной, если:

- [ ] Описаны агенты и скиллы.
- [ ] Указаны глобальные пути `C:\Users\andre\.config\opencode\agents` и `C:\Users\andre\.config\opencode\skills`.
- [ ] Описана обязательная работа через ветки.
- [ ] Описан запрет merge без тестов.
- [ ] Создана универсальная структура папок.
- [ ] Все изменения привязаны к корню запуска LLM.
- [ ] Архитектура модульная и расширяемая.
- [ ] Есть типовые пути файлов.
- [ ] Есть инструкции для экономии токенов.
- [ ] Описан локальный GitLab.
- [ ] Описаны проекты и инфраструктура отдельно.
- [ ] Описаны временные файлы и версионируемые артефакты.
- [ ] Артефакты имеют статусы `todo`, `in_progress`, `done`.
- [ ] Артефакты хранятся в Markdown.

---

## 44. Краткий обязательный регламент

Если нужно коротко, правила такие:

```text
1. Любая задача начинается с артефакта.
2. Любое изменение делается в отдельной ветке.
3. Любой код сопровождается тестами.
4. Любой merge только после зелёного CI.
5. Любое техническое изменение документируется в GitLab и artifacts/.
6. Любая инфраструктура хранится в infra/.
7. Любой проект хранится в projects/.
8. Любые временные файлы — в tmp/.
9. Любые значимые артефакты — в artifacts/.
10. LLM читает только спецификацию, состояние, индекс и нужные файлы.
```

---

## 45. Следующие практические шаги

После сохранения этой спецификации выполните:

```bash
mkdir -p .opencode/agents .opencode/skills
mkdir -p projects infra artifacts tmp docs scripts
mkdir -p artifacts/tasks artifacts/requirements artifacts/design
mkdir -p artifacts/test-reports artifacts/reviews artifacts/infra-plans
mkdir -p artifacts/decisions artifacts/releases artifacts/actions
mkdir -p docs/gitlab docs/adr docs/runbooks docs/api docs/architecture
mkdir -p infra/docker/gitlab infra/terraform infra/ansible infra/jenkins infra/k8s infra/monitoring
mkdir -p .gitlab/issue_templates .gitlab/merge_request_templates .gitlab/ci
mkdir -p .github/workflows

touch STATE.md PROJECT_MAP.md CHANGELOG.md README.md Makefile
touch artifacts/INDEX.md
touch .opencode/instructions.md
```

Затем создать базовые файлы:

```text
STATE.md
PROJECT_MAP.md
artifacts/INDEX.md
.opencode/instructions.md
docs/gitlab/SETUP.md
docs/gitlab/WORKFLOW.md
```

После этого открыть MR:

```bash
git checkout -b chore/init-sdd-workspace
git add .
git commit -m "chore: initialize SDD workspace and specification"
git push -u origin chore/init-sdd-workspace
```

Merge только после прохождения CI.
---

## 46. Marketplace Architecture Specification

**Р¤Р°Р№Р»:** `./SPECIFICATION_SDD.md` (Section 46+)  
**Р’РµСЂСЃРёСЏ:** `1.0.0`  
**Р”Р°С‚Р°:** `2026-07-26`  
**РЎС‚Р°С‚СѓСЃ:** `Draft`  
**Р’Р»Р°РґРµР»РµС†:** `andre`  
**РќР°Р·РЅР°С‡РµРЅРёРµ:** РІС‹СЃРѕРєРѕСѓСЂРѕРІРЅРµРІР°СЏ Р°СЂС…РёС‚РµРєС‚СѓСЂР° РјР°СЂРєРµС‚РїР»РµР№СЃР° (Р°РЅР°Р»РѕРі Wildberries/Ozon)

---

### 46.1. РћР±Р·РѕСЂ СЃРёСЃС‚РµРјС‹

```
+-----------------------------------------------------------------+
|                    Client Tier (Web / Mobile)                   |
|                    CDN / WAF / API Gateway                      |
+------------------+--------------------------------+-------------+
                   | HTTPS / WebSocket               | HTTPS
                   v                                v
+---------------------------+       +--------------------------------+
|   Frontend Services       |       |   Mobile Backend (BFF)         |
|   (Node.js / NestJS)      |       |   (Node.js / NestJS)           |
+----------+----------------+       +------------+-------------------+
           | gRPC / REST                       | gRPC / REST
           v                                  v
+------------------------------------------------------------------+
|                    Service Mesh (Istio / Linkerd)                |
|                    +------------------------------------------+  |
|                    |          Kafka / RabbitMQ (Event Bus)     |  |
|                    +------------------------------------------+  |
+-------+-----------+-----------+-----------+-----------+----------+
        |           |           |           |           |          |
        v           v           v           v           v          v
+----------+ +----------+ +----------+ +----------+ +----------+ +----------+
| Catalog  | |  Cart    | | Order    | | Payment  | | User     | | Search   |
| Service  | | Service  | | Service  | | Service  | | Service  | | Service  |
| (Go)     | | (Go)     | | (Go)     | | (Go)     | | (Node)   | | (Python) |
+----------+ +----------+ +----------+ +----------+ +----------+ +----------+
        |           |           |           |           |          |
        v           v           v           v           v          v
+----------+ +----------+ +----------+ +----------+ +----------+ +----------+
| Logistics| |  AI/ML   | |  Data    | |  Auth    | |  Notif   | |  Audit   |
| Service  | | Service  | | Pipeline | | Service  | | Service  | | Service  |
| (Go)     | | (Python) | | (Python) | | (Node)   | | (Go)     | | (Go)     |
+----------+ +----------+ +----------+ +----------+ +----------+ +----------+
        |           |           |           |           |          |
        v           v           v           v           v          v
+------------------------------------------------------------------+
|                    Data Tier                                       |
|  PostgreSQL  |  MongoDB / Cassandra  |  Redis Cluster             |
|  (Relational)|  (Catalog / Logs)     |  (Cache / Sessions)       |
|  TimescaleDB |  Elasticsearch        |  (Rate Limiting)          |
|  (Metrics)   |  (Search Index)       |                            |
+------------------------------------------------------------------+
```

---

### 46.2. Domain Boundaries (РіСЂР°РЅРёС†С‹ СЃРµСЂРІРёСЃРѕРІ)

| # | РЎРµСЂРІРёСЃ | Р”РѕРјРµРЅ | РЇР·С‹Рє | РЎС‚РµРє | DB | РЈСЂРѕРІРµРЅСЊ РЅР°РіСЂСѓР·РєРё |
|---|--------|-------|------|------|----|:-:|
| 1 | `catalog-service` | РљР°С‚Р°Р»РѕРі С‚РѕРІР°СЂРѕРІ | Go | Fiber / gRPC | MongoDB (С‚РѕРІР°СЂС‹), PostgreSQL (РєР°С‚РµРіРѕСЂРёРё/Р±СЂРµРЅРґС‹), Redis (РєСЌС€) | РєСЂРёС‚РёС‡РµСЃРєРёР№ |
| 2 | `search-service` | РџРѕРёСЃРє | Python | FastAPI / Elasticsearch | Elasticsearch | РєСЂРёС‚РёС‡РµСЃРєРёР№ |
| 3 | `user-service` | РџРѕР»СЊР·РѕРІР°С‚РµР»Рё | Node.js / NestJS | Fastify / gRPC | PostgreSQL, Redis (СЃРµСЃСЃРёРё) | РІС‹СЃРѕРєРёР№ |
| 4 | `auth-service` | РђРІС‚РѕСЂРёР·Р°С†РёСЏ | Go | Gin / gRPC | PostgreSQL, Redis | РєСЂРёС‚РёС‡РµСЃРєРёР№ |
| 5 | `cart-service` | РљРѕСЂР·РёРЅР° | Go | Fiber / gRPC | Redis (РєРѕСЂР·РёРЅР°), PostgreSQL (РёСЃС‚РѕСЂРёСЏ) | РІС‹СЃРѕРєРёР№ |
| 6 | `order-service` | Р—Р°РєР°Р·С‹ | Go | Fiber / gRPC | PostgreSQL | РєСЂРёС‚РёС‡РµСЃРєРёР№ |
| 7 | `payment-service` | РћРїР»Р°С‚Р° | Go | Gin / gRPC | PostgreSQL | РєСЂРёС‚РёС‡РµСЃРєРёР№ |
| 8 | `logistics-service` | Р›РѕРіРёСЃС‚РёРєР° / РґРѕСЃС‚Р°РІРєР° | Go | Fiber / gRPC | PostgreSQL, MongoDB (С‚СЂРµРєРёРЅРі) | РІС‹СЃРѕРєРёР№ |
| 9 | `notification-service` | РЈРІРµРґРѕРјР»РµРЅРёСЏ | Go | Fiber / AMQP | MongoDB (С€Р°Р±Р»РѕРЅС‹), Redis (РѕС‡РµСЂРµРґРё) | СЃСЂРµРґРЅРёР№ |
| 10 | `ai-recommendation-service` | Р РµРєРѕРјРµРЅРґР°С†РёРё / AI | Python | FastAPI / gRPC | MongoDB, Redis (embedding cache) | СЃСЂРµРґРЅРёР№ |
| 11 | `data-pipeline` | ETL / Р°РЅР°Р»РёС‚РёРєР° | Python | Airflow / Spark | ClickHouse, S3 | СЃСЂРµРґРЅРёР№ |
| 12 | `audit-service` | РђСѓРґРёС‚ / Р»РѕРіРё | Go | Fiber / AMQP | MongoDB, Elasticsearch | СЃСЂРµРґРЅРёР№ |
| 13 | `pricing-service` | Р¦РµРЅРѕРѕР±СЂР°Р·РѕРІР°РЅРёРµ | Go | Fiber / gRPC | PostgreSQL, Redis | РІС‹СЃРѕРєРёР№ |
| 14 | `inventory-service` | РЎРєР»Р°Рґ / РѕСЃС‚Р°С‚РєРё | Go | Fiber / gRPC | PostgreSQL, Redis | РІС‹СЃРѕРєРёР№ |
| 15 | `review-rating-service` | РћС‚Р·С‹РІС‹ Рё СЂРµР№С‚РёРЅРіРё | Node.js / NestJS | Fastify / gRPC | PostgreSQL | СЃСЂРµРґРЅРёР№ |
| 16 | `seller-service` | РљР°Р±РёРЅРµС‚ РїСЂРѕРґР°РІС†Р° | Node.js / NestJS | Fastify / REST | PostgreSQL, S3 (С„РѕС‚Рѕ) | РІС‹СЃРѕРєРёР№ |
| 17 | `admin-service` | РђРґРјРёРЅ-РїР°РЅРµР»СЊ Р±СЌРєРµРЅРґ | Node.js / NestJS | Fastify / REST | PostgreSQL | РЅРёР·РєРёР№ |
| 18 | `bff-frontend` | Backend for Frontend | Node.js / NestJS | Fastify / GraphQL | Redis (РєСЌС€ РѕС‚РІРµС‚РѕРІ) | РєСЂРёС‚РёС‡РµСЃРєРёР№ |
| 19 | `bff-mobile` | Backend for Mobile | Node.js / NestJS | Fastify / REST | Redis (РєСЌС€ РѕС‚РІРµС‚РѕРІ) | РєСЂРёС‚РёС‡РµСЃРєРёР№ |

---

### 46.3. Communication Protocols (РїСЂРѕС‚РѕРєРѕР»С‹ РІР·Р°РёРјРѕРґРµР№СЃС‚РІРёСЏ)

| РџР°СЂР° СЃРµСЂРІРёСЃРѕРІ | РџСЂРѕС‚РѕРєРѕР» | РќР°РїСЂР°РІР»РµРЅРёРµ | Р¤РѕСЂРјР°С‚ | РћР±РѕСЃРЅРѕРІР°РЅРёРµ |
|---|---|---|---|---|
| Gateway -> BFF | HTTPS / REST | req | JSON | СЃС‚Р°РЅРґР°СЂС‚РЅС‹Р№ HTTP |
| BFF -> catalog-service | gRPC | req/res | Protobuf | РЅРёР·РєР°СЏ Р·Р°РґРµСЂР¶РєР°, strong typing |
| BFF -> user-service | gRPC | req/res | Protobuf | СЃС‚Р°РЅРґР°СЂС‚РЅС‹Р№ РїР°С‚С‚РµСЂРЅ |
| BFF -> search-service | HTTPS / REST | req/res | JSON | Elasticsearch API |
| BFF -> cart-service | gRPC | req/res | Protobuf | СЃРёРЅС…СЂРѕРЅРЅС‹Р№ РґРѕСЃС‚СѓРї |
| BFF -> order-service | gRPC | req/res | Protobuf | РєСЂРёС‚РёС‡РµСЃРєРёР№ РґРѕРјРµРЅ |
| BFF -> payment-service | gRPC | req/res | Protobuf | РєСЂРёС‚РёС‡РµСЃРєРёР№ РґРѕРјРµРЅ |
| BFF -> logistics-service | gRPC | req/res | Protobuf | СЃРёРЅС…СЂРѕРЅРЅС‹Р№ РґРѕСЃС‚СѓРї |
| BFF -> ai-recommendation-service | gRPC | req/res | Protobuf | batch inference |
| order-service -> payment-service | gRPC (sync) + Kafka (async) | req/event | Protobuf / JSON | РѕРїР»Р°С‚Р° СЃРёРЅС…СЂРѕРЅРЅРѕ, РїРѕРґС‚РІРµСЂР¶РґРµРЅРёРµ Р°СЃРёРЅС…СЂРѕРЅРЅРѕ |
| order-service -> inventory-service | gRPC | req/res | Protobuf | Р±Р»РѕРєРёСЂРѕРІРєР° РѕСЃС‚Р°С‚РєРѕРІ |
| order-service -> notification-service | Kafka (async) | event | JSON | РґРѕСЃС‚Р°РІРєР° СѓРІРµРґРѕРјР»РµРЅРёР№ |
| payment-service -> notification-service | Kafka (async) | event | JSON | СѓРІРµРґРѕРјР»РµРЅРёРµ РѕР± РѕРїР»Р°С‚Рµ |
| catalog-service -> search-service | Kafka (async) | event | JSON | РёРЅРґРµРєСЃР°С†РёСЏ РїСЂРё РёР·РјРµРЅРµРЅРёРё РєР°С‚Р°Р»РѕРіР° |
| any -> audit-service | Kafka (async) | event | JSON | Р°СѓРґРёС‚ РІСЃРµС… РґРµР№СЃС‚РІРёР№ |
| any -> data-pipeline | Kafka (async) | event | JSON | ETL РІ Р°РЅР°Р»РёС‚РёРєСѓ |
| pricing-service -> catalog-service | Kafka (async) | event | JSON | РѕР±РЅРѕРІР»РµРЅРёРµ С†РµРЅ |
| seller-service -> catalog-service | gRPC | req/res | Protobuf | СѓРїСЂР°РІР»РµРЅРёРµ РєР°С‚Р°Р»РѕРіРѕРј |
| review-rating-service -> catalog-service | Kafka (async) | event | JSON | РѕР±РЅРѕРІР»РµРЅРёРµ СЂРµР№С‚РёРЅРіР° С‚РѕРІР°СЂР° |
| notification-service -> external (email/SMS/push) | HTTPS (outbound) | req | JSON | РІРЅРµС€РЅРёРµ РїСЂРѕРІР°Р№РґРµСЂС‹ |

---

### 46.4. Data Schema: Catalog Domain

#### 46.4.1. MongoDB вЂ” documents (С‚РѕРІР°СЂС‹)

```yaml
collection: products
schema:
  _id: ObjectId
  sku: string (unique, indexed)
  name: string (full-text)
  description: string (full-text)
  slug: string (unique, indexed)
  category:
    id: ObjectId (ref: categories)
    path: string (breadcrumb: "Electronics > Smartphones > iPhone")
    level: int
  brand:
    id: ObjectId (ref: brands)
    name: string
  seller:
    id: ObjectId (ref: sellers)
    name: string
  price:
    original: decimal
    current: decimal
    currency: string (ISO 4217)
    discount_percent: int
    updated_at: ISODate
  inventory:
    total: int
    available: int
    reserved: int
    warehouses:
      - warehouse_id: string
        quantity: int
  attributes:
    - key: string
      value: string
      type: string (text / number / boolean / enum / color)
  media:
    images:
      - url: string
        thumbnail: string
        alt: string
        order: int
    videos:
      - url: string
        thumbnail: string
    catalogs:
      - url: string
  variants:
    - sku: string
      name: string
      attributes:
        - key: string
          value: string
      price_override: decimal
      inventory_override: int
  status: enum (draft / published / archived / discontinued)
  rating:
    average: float
    count: int
  seo:
    title: string
    description: string
    keywords: [string]
  metadata:
    created_by: ObjectId
    created_at: ISODate
    updated_at: ISODate
    version: int
  indexes:
    - sku (unique)
    - slug (unique)
    - category.id
    - brand.id
    - seller.id
    - status
    - price.current
    - rating.average
    - full-text: [name, description]
```

#### 46.4.2. PostgreSQL вЂ” categories, brands, attributes (СЃРїСЂР°РІРѕС‡РЅРёРєРё)

```sql
-- categories
CREATE TABLE categories (
    id          BIGSERIAL PRIMARY KEY,
    parent_id   BIGINT REFERENCES categories(id),
    name        VARCHAR(255) NOT NULL,
    slug        VARCHAR(255) NOT NULL UNIQUE,
    description TEXT,
    sort_order  INT DEFAULT 0,
    is_active   BOOLEAN DEFAULT TRUE,
    created_at  TIMESTAMPTZ DEFAULT NOW(),
    updated_at  TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX idx_categories_parent ON categories(parent_id);
CREATE INDEX idx_categories_slug ON categories(slug);

-- brands
CREATE TABLE brands (
    id          BIGSERIAL PRIMARY KEY,
    name        VARCHAR(255) NOT NULL,
    slug        VARCHAR(255) NOT NULL UNIQUE,
    logo_url    VARCHAR(512),
    is_active   BOOLEAN DEFAULT TRUE,
    created_at  TIMESTAMPTZ DEFAULT NOW()
);

-- product_attributes (Р°С‚СЂРёР±СѓС‚С‹ РєР°С‚Р°Р»РѕРіР°)
CREATE TABLE product_attributes (
    id          BIGSERIAL PRIMARY KEY,
    category_id BIGINT REFERENCES categories(id),
    name        VARCHAR(255) NOT NULL,
    type        VARCHAR(50) NOT NULL,
    is_filter   BOOLEAN DEFAULT FALSE,
    is_sortable BOOLEAN DEFAULT FALSE,
    sort_order  INT DEFAULT 0,
    created_at  TIMESTAMPTZ DEFAULT NOW()
);

-- attribute_values (Р·РЅР°С‡РµРЅРёСЏ РґР»СЏ enum-Р°С‚СЂРёР±СѓС‚РѕРІ)
CREATE TABLE attribute_values (
    id              BIGSERIAL PRIMARY KEY,
    attribute_id    BIGINT REFERENCES product_attributes(id),
    value           VARCHAR(255) NOT NULL,
    display_value   VARCHAR(255),
    sort_order      INT DEFAULT 0,
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE(attribute_id, value)
);
```

---

### 46.5. Data Schema: Order Domain

#### 46.5.1. PostgreSQL вЂ” orders (РѕСЃРЅРѕРІРЅС‹Рµ С‚Р°Р±Р»РёС†С‹)

```sql
-- orders
CREATE TABLE orders (
    id              BIGSERIAL PRIMARY KEY,
    order_number    VARCHAR(32) NOT NULL UNIQUE,
    user_id         BIGINT NOT NULL REFERENCES users(id),
    status          VARCHAR(50) NOT NULL,
    total_amount    DECIMAL(15, 2) NOT NULL,
    discount_amount DECIMAL(15, 2) DEFAULT 0,
    shipping_amount DECIMAL(15, 2) DEFAULT 0,
    tax_amount      DECIMAL(15, 2) DEFAULT 0,
    payment_amount  DECIMAL(15, 2) NOT NULL,
    currency        VARCHAR(3) DEFAULT 'RUB',
    payment_status  VARCHAR(30) DEFAULT 'pending',
    shipping_status VARCHAR(30) DEFAULT 'pending',
    tracking_number VARCHAR(64),
    delivery_address JSONB NOT NULL,
    notes           TEXT,
    placed_at       TIMESTAMPTZ,
    completed_at    TIMESTAMPTZ,
    cancelled_at    TIMESTAMPTZ,
    cancelled_by    VARCHAR(50),
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW(),
    INDEX idx_orders_user (user_id),
    INDEX idx_orders_status (status),
    INDEX idx_orders_number (order_number),
    INDEX idx_orders_placed (placed_at)
);

-- order_items
CREATE TABLE order_items (
    id              BIGSERIAL PRIMARY KEY,
    order_id        BIGINT NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    product_sku     VARCHAR(64) NOT NULL,
    product_name    VARCHAR(512) NOT NULL,
    product_image   VARCHAR(512),
    seller_id       BIGINT NOT NULL,
    quantity        INT NOT NULL,
    unit_price      DECIMAL(12, 2) NOT NULL,
    total_price     DECIMAL(15, 2) NOT NULL,
    discount_amount DECIMAL(12, 2) DEFAULT 0,
    tax_rate        DECIMAL(5, 4) DEFAULT 0,
    attributes      JSONB,
    created_at      TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX idx_order_items_order ON order_items(order_id);
CREATE INDEX idx_order_items_sku ON order_items(product_sku);

-- order_status_history
CREATE TABLE order_status_history (
    id          BIGSERIAL PRIMARY KEY,
    order_id    BIGINT NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    from_status VARCHAR(50),
    to_status   VARCHAR(50) NOT NULL,
    reason      TEXT,
    actor       VARCHAR(50),
    metadata    JSONB,
    created_at  TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX idx_order_status_history_order ON order_status_history(order_id);

-- order_payments
CREATE TABLE order_payments (
    id              BIGSERIAL PRIMARY KEY,
    order_id        BIGINT NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    payment_id      VARCHAR(64) NOT NULL,
    provider        VARCHAR(50) NOT NULL,
    amount          DECIMAL(15, 2) NOT NULL,
    currency        VARCHAR(3) DEFAULT 'RUB',
    status          VARCHAR(30) NOT NULL,
    transaction_id  VARCHAR(128),
    raw_response    JSONB,
    processed_at    TIMESTAMPTZ,
    created_at      TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX idx_order_payments_order ON order_payments(order_id);

-- order_shipments
CREATE TABLE order_shipments (
    id              BIGSERIAL PRIMARY KEY,
    order_id        BIGINT NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    tracking_number VARCHAR(64),
    carrier         VARCHAR(100),
    status          VARCHAR(30) NOT NULL,
    origin          VARCHAR(255),
    destination     VARCHAR(255),
    estimated_at    TIMESTAMPTZ,
    delivered_at    TIMESTAMPTZ,
    metadata        JSONB,
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX idx_order_shipments_order ON order_shipments(order_id);
CREATE INDEX idx_order_shipments_tracking ON order_shipments(tracking_number);

-- order_refunds
CREATE TABLE order_refunds (
    id              BIGSERIAL PRIMARY KEY,
    order_id        BIGINT NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    payment_id      BIGINT REFERENCES order_payments(id),
    amount          DECIMAL(15, 2) NOT NULL,
    reason          VARCHAR(255),
    status          VARCHAR(30) NOT NULL,
    initiated_by    VARCHAR(50),
    processed_at    TIMESTAMPTZ,
    created_at      TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX idx_order_refunds_order ON order_refunds(order_id);
```

---

### 46.6. Event Schema (Kafka Topics)

| Topic | Producer | Consumer | Р¤РѕСЂРјР°С‚ | РћРїРёСЃР°РЅРёРµ |
|---|---|---|---|---|
| `orders.created` | order-service | payment, inventory, notification | JSON | РќРѕРІС‹Р№ Р·Р°РєР°Р· |
| `orders.confirmed` | order-service | payment, logistics | JSON | Р—Р°РєР°Р· РїРѕРґС‚РІРµСЂР¶РґС‘РЅ |
| `orders.paid` | payment-service | order-service, notification | JSON | РћРїР»Р°С‚Р° РїСЂРѕС€Р»Р° |
| `orders.shipped` | logistics-service | order-service, notification | JSON | Р—Р°РєР°Р· РѕС‚РїСЂР°РІР»РµРЅ |
| `orders.delivered` | logistics-service | order-service, rating | JSON | Р—Р°РєР°Р· РґРѕСЃС‚Р°РІР»РµРЅ |
| `orders.cancelled` | order-service / payment-service | notification, audit | JSON | Р—Р°РєР°Р· РѕС‚РјРµРЅС‘РЅ |
| `orders.refunded` | payment-service | order-service, notification | JSON | Р’РѕР·РІСЂР°С‚ СЃСЂРµРґСЃС‚РІ |
| `products.created` | catalog-service / seller-service | search, data-pipeline | JSON | РќРѕРІС‹Р№ С‚РѕРІР°СЂ |
| `products.updated` | catalog-service / seller-service | search, pricing | JSON | РћР±РЅРѕРІР»РµРЅРёРµ С‚РѕРІР°СЂР° |
| `products.deleted` | catalog-service | search, inventory | JSON | РЈРґР°Р»РµРЅРёРµ С‚РѕРІР°СЂР° |
| `products.price_changed` | pricing-service | catalog-service, search | JSON | РР·РјРµРЅРµРЅРёРµ С†РµРЅС‹ |
| `products.inventory_changed` | inventory-service | catalog-service | JSON | РР·РјРµРЅРµРЅРёРµ РѕСЃС‚Р°С‚РєРѕРІ |
| `users.registered` | user-service | notification, data-pipeline, audit | JSON | Р РµРіРёСЃС‚СЂР°С†РёСЏ |
| `users.updated` | user-service | notification | JSON | РћР±РЅРѕРІР»РµРЅРёРµ РїСЂРѕС„РёР»СЏ |
| `users.verified` | auth-service | user-service, notification | JSON | Р’РµСЂРёС„РёРєР°С†РёСЏ |
| `payments.completed` | payment-service | order-service, audit | JSON | РџР»Р°С‚С‘Р¶ Р·Р°РІРµСЂС€С‘РЅ |
| `payments.failed` | payment-service | order-service, notification | JSON | РџР»Р°С‚С‘Р¶ РѕС‚РєР»РѕРЅС‘РЅ |
| `payments.refunded` | payment-service | order-service, audit | JSON | Р’РѕР·РІСЂР°С‚ РїР»Р°С‚РµР¶Р° |
| `search.indexed` | search-service | вЂ” | JSON | РРЅРґРµРєСЃР°С†РёСЏ (РІРЅСѓС‚СЂРµРЅРЅРёР№) |
| `notifications.sent` | notification-service | audit | JSON | РћС‚РїСЂР°РІР»РµРЅРѕ СѓРІРµРґРѕРјР»РµРЅРёРµ |
| `ratings.created` | review-rating-service | catalog-service | JSON | РќРѕРІС‹Р№ РѕС‚Р·С‹РІ/СЂРµР№С‚РёРЅРі |
| `audit.event` | all services | audit-service | JSON | РђСѓРґРёС‚ РІСЃРµС… РґРµР№СЃС‚РІРёР№ |
| `analytics.event` | all services | data-pipeline | JSON | РђРЅР°Р»РёС‚РёС‡РµСЃРєРёРµ СЃРѕР±С‹С‚РёСЏ |

---

### 46.7. Fault Tolerance Architecture (РћС‚РєР°Р·РѕСѓСЃС‚РѕР№С‡РёРІРѕСЃС‚СЊ)

#### 46.7.1. Circuit Breaker Pattern

```
+-------------+     gRPC     +-------------+
|  Caller     | ---------->  |  Callee     |
|  Service    |              |  Service    |
+-------------+              +-------------+
       |                            |
       |  +-------------------------+
       |  | Circuit Breaker (per dependency)
       |  v
       |  State Machine:
       |  +----------+    timeout    +----------+
       |  | CLOSED   | ---------->  | OPEN     |
       |  |          |              |          |
       |  | OK       | <----------- | Failures |
       |  |          |  half-open   | > thresh |
       |  +----------+              +----------+
       |                            |
       |                    +-------+
       |                    v
       |               +----------+
       |               | HALF-OPEN |
       |               | (probe)   |
       |               +----------+
       v
    Metrics:
    - success_count
    - failure_count
    - failure_rate
    - last_failure_at
    - state transitions
```

Circuit Breaker Configuration per service:

| Dependency | Failure Threshold | Timeout | Half-Open Max Calls | Fallback |
|---|:-:|:-:|:-:|---|
| PostgreSQL (same service) | N/A (connection pool) | N/A | N/A | Connection pool retry |
| Redis (cache) | 5 failures / 10s | 5s | 3 | Return stale cache / empty |
| gRPC peer service | 10 failures / 30s | 3s | 2 | Cached response / graceful degradation |
| Kafka (produce) | 20 failures / 60s | 10s | 5 | Local retry queue |
| Kafka (consume) | N/A | N/A | N/A | DLQ (Dead Letter Queue) |
| External payment API | 5 failures / 30s | 15s | 1 | Queue for retry |
| External search (ES) | 10 failures / 30s | 5s | 3 | Fallback to DB query |
| S3 / CDN | 15 failures / 60s | 10s | 5 | Serve cached / placeholder |

#### 46.7.2. Retry Policy

| Scenario | Strategy | Max Retries | Backoff | Jitter |
|---|:-:|---|---|:-:|
| gRPC internal call | Exponential | 3 | 100ms -> 200ms -> 400ms | +/-25% |
| HTTP external API | Exponential | 5 | 500ms -> 1s -> 2s -> 4s -> 8s | +/-20% |
| DB query | Linear | 2 | 50ms, 100ms | No |
| Redis operation | Linear | 3 | 20ms, 40ms, 80ms | No |
| Kafka produce | Fixed | 10 | 1s | No |
| Kafka consume (reprocess) | Exponential | 5 | 1s -> 5s -> 30s -> 2m -> 10m | +/-10% |
| Payment provider | Exponential | 3 | 2s -> 10s -> 30s | +/-15% |
| Email/SMS (async) | Fixed | 5 | 5m | No |

Retry-able errors:
- `UNAVAILABLE`, `DEADLINE_EXCEEDED`, `RESOURCE_EXHAUSTED` (gRPC)
- `ECONNRESET`, `ETIMEDOUT`, `EAI_AGAIN` (HTTP)
- `READ_TIMEOUT`, `CONNECTION_TIMEOUT` (DB)

Non-retry-able errors:
- `INVALID_ARGUMENT`, `NOT_FOUND`, `ALREADY_EXISTS` (gRPC)
- `400`, `404`, `422`, `409` (HTTP)
- `FOREIGN_KEY_VIOLATION`, `UNIQUE_VIOLATION` (DB)

#### 46.7.3. Dead Letter Queue (DLQ) Strategy

```
Kafka Topic: <original-topic>.dlq

Schema:
{
    "original_topic": string,
    "original_partition": int,
    "original_offset": int,
    "message": <original_payload>,
    "error": string,
    "retry_count": int,
    "last_error": string,
    "failed_at": ISODate,
    "service": string
}
```

DLQ Processing:
1. Consumer monitors DLQ topics
2. Alert on new DLQ messages (PagerDuty / Slack)
3. Manual review or automated reprocessing (max 3 reprocesses)
4. After max reprocesses: archive to S3 + notify owner

#### 46.7.4. Multi-Region Deployment (Conceptual)

```
              +-------------------------------------+
              |         Global Load Balancer          |
              |        (CloudFlare / Route53)         |
              +-----+--------------+-----------------+
                    |              |
                    v              v
        +-------------------+  +-------------------+
        |   Region: EU-CENTRAL  |  Region: EU-WEST  |
        |   (Primary)           |  (DR / Active-Passive)
        +---+---+---+---+------+  +---+---+---+---+
            |   |   |   |                 |   |   |   |
        +---v---v---v---v-------+  +-----v---v---v---+
        |  K8s Cluster          |  |  K8s Cluster    |
        |  (7 nodes)            |  |  (3 nodes)      |
        |                       |  |                 |
        |  Go svcs              |  |  Go svcs        |
        |  Node svcs            |  |  Go svcs        |
        |  Python svcs          |  |  Python svcs    |
        |  Kafka (3)            |  |  Kafka (1)      |
        |  PG (primary + repl)  |  |  PG (replica)   |
        +-----------------------+  +-----------------+
              |                          |
              v                          v
        +-------------------------------------+
        |   Kafka MirrorMaker 2 (async)       |
        |   PG Stream Replication (sync)       |
        |   Redis Sentinel (cross-region)      |
        |   S3 Cross-Region Replication        |
        +-------------------------------------+
```

| Component | Primary Region | DR Region | Sync Mode | RPO | RTO |
|---|:-:|:-:|---|:-:|:-:|
| PostgreSQL | EU-Central | EU-West | Streaming replication (sync) | ~0 | < 5 min |
| Kafka | EU-Central | EU-West | MirrorMaker 2 (async) | < 1 min | < 10 min |
| Redis | EU-Central | EU-West | Sentinel failover | ~30s | < 1 min |
| MongoDB | EU-Central | EU-West | Replica set (async) | ~5s | < 10 min |
| Elasticsearch | EU-Central | EU-West | Snapshot + restore | N/A | < 30 min |
| S3 / CDN | Multi-region | Multi-region | CRR (cross-region) | ~1 min | < 5 min |
| K8s Pods | EU-Central | EU-West | Auto-scaling | N/A | < 3 min |

---

### 46.8. Infrastructure Topology

#### 46.8.1. Kubernetes Namespace Structure

```yaml
namespaces:
  - platform      # Kafka, Redis, PostgreSQL, Elasticsearch (operators)
  - catalog       # catalog-service, inventory-service
  - commerce      # cart-service, order-service, pricing-service
  - payment       # payment-service, billing-service
  - users         # user-service, auth-service
  - search        # search-service, elastic-operator
  - logistics     # logistics-service
  - ai            # ai-recommendation-service, ml-models
  - notifications # notification-service
  - admin         # admin-service, seller-service
  - observability # Prometheus, Grafana, Jaeger, Loki
  - ingress       # API Gateway, BFF services
```

#### 46.8.2. Terraform Module Structure

```
infra/terraform/
+-- modules/
|   +-- cluster/              # K8s cluster (EKS/GKE)
|   +-- networking/           # VPC, subnets, ALB, service mesh
|   +-- database/             # RDS, ElastiCache, MongoDB Atlas
|   +-- kafka/                # MSK / Strimzi on K8s
|   +-- elasticsearch/        # Elastic Cloud / ECK
|   +-- monitoring/           # Prometheus, Grafana, Alertmanager
|   +-- storage/              # S3 buckets, CloudFront
|   +-- security/             # IAM, KMS, WAF, secrets
+-- environments/
|   +-- dev/
|   +-- staging/
|   +-- prod/
+-- state/
    +-- dev.tfstate
    +-- staging.tfstate
    +-- prod.tfstate
```

#### 46.8.3. Monitoring Stack

| Component | Purpose | Metrics Collected |
|---|---|---|
| Prometheus | Metrics collection | Service latency, error rate, throughput, resource usage |
| Grafana | Dashboards & alerts | Business KPIs, SLOs, capacity planning |
| Jaeger / Tempo | Distributed tracing | Request flow across services, latency hotspots |
| Loki | Log aggregation | Structured logs, error patterns |
| Alertmanager | Alert routing | PagerDuty, Slack, email notifications |
| Blackbox exporter | Health checks | HTTP/TCP probes, DNS resolution |

Key SLOs:

| Service | SLO | Target |
|---|:-:|
| All services | Availability | 99.95% |
| catalog-service | P99 latency | < 200ms |
| search-service | P99 latency | < 100ms |
| order-service | Availability | 99.99% |
| payment-service | Availability | 99.99% |
| auth-service | Availability | 99.99% |
| All services | Error rate | < 0.1% |
| DB replication | Lag | < 1s |

---

### 46.9. Service Registry (projects/<service>/)

| # | Project | Path | Language | Status |
|---|---------|------|----------|:-:|
| 1 | `bff-frontend` | `projects/bff-frontend/` | Node.js | draft |
| 2 | `bff-mobile` | `projects/bff-mobile/` | Node.js | draft |
| 3 | `catalog-service` | `projects/catalog-service/` | Go | draft |
| 4 | `search-service` | `projects/search-service/` | Python | draft |
| 5 | `user-service` | `projects/user-service/` | Node.js | draft |
| 6 | `auth-service` | `projects/auth-service/` | Go | draft |
| 7 | `cart-service` | `projects/cart-service/` | Go | draft |
| 8 | `order-service` | `projects/order-service/` | Go | draft |
| 9 | `payment-service` | `projects/payment-service/` | Go | draft |
| 10 | `logistics-service` | `projects/logistics-service/` | Go | draft |
| 11 | `notification-service` | `projects/notification-service/` | Go | draft |
| 12 | `ai-recommendation-service` | `projects/ai-recommendation-service/` | Python | draft |
| 13 | `data-pipeline` | `projects/data-pipeline/` | Python | draft |
| 14 | `audit-service` | `projects/audit-service/` | Go | draft |
| 15 | `pricing-service` | `projects/pricing-service/` | Go | draft |
| 16 | `inventory-service` | `projects/inventory-service/` | Go | draft |
| 17 | `review-rating-service` | `projects/review-rating-service/` | Node.js | draft |
| 18 | `seller-service` | `projects/seller-service/` | Node.js | draft |
| 19 | `admin-service` | `projects/admin-service/` | Node.js | draft |

---

### 46.10. ADR Register (Architecture Decision Records)

| ADR ID | Title | Status | Description |
|---|---|:-:|---|
| ADR-001 | Microservices architecture | Accepted | Split into 19 bounded contexts |
| ADR-002 | Go for critical services | Accepted | High throughput, low latency, small footprint |
| ADR-003 | Node.js/NestJS for business logic | Accepted | Fast development, strong typing, ecosystem |
| ADR-004 | Python for AI/ML/Data | Accepted | ML libraries, data processing |
| ADR-005 | gRPC for internal comms | Accepted | Protobuf, low overhead, strong contracts |
| ADR-006 | REST for external APIs | Accepted | Broad compatibility, caching |
| ADR-007 | Kafka for event streaming | Accepted | High throughput, durable, replayable |
| ADR-008 | PostgreSQL for transactional data | Accepted | ACID, mature, wide adoption |
| ADR-009 | MongoDB for catalog documents | Accepted | Flexible schema, document model |
| ADR-010 | Elasticsearch for search | Accepted | Full-text, aggregations, proven |
| ADR-011 | Redis for caching and sessions | Accepted | In-memory speed, rich data structures |
| ADR-012 | Circuit breaker pattern | Accepted | Fail fast, prevent cascade failures |
| ADR-013 | Multi-region active-passive | Accepted | Cost-effective DR, simpler ops |
| ADR-014 | Kubernetes for orchestration | Accepted | Industry standard, auto-scaling |
| ADR-015 | Terraform for IaC | Accepted | Declarative, state management, multi-provider |
