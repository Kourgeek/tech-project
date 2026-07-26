# GitLab Workflow Guide

## 1. Branch Types

| Type | Pattern | Example |
|---|---|---|
| Feature | `feature/<TASK-ID>-<short-slug>` | `feature/TASK-001-auth-login` |
| Bugfix | `bugfix/<BUG-ID>-<short-slug>` | `bugfix/BUG-014-token-refresh` |
| Hotfix | `hotfix/<BUG-ID>-<short-slug>` | `hotfix/BUG-021-login-500` |
| Infrastructure | `infra/<TASK-ID>-<short-slug>` | `infra/TASK-007-terraform-ecs` |
| Docs | `docs/<TASK-ID>-<short-slug>` | `docs/TASK-009-api-docs` |
| Chore | `chore/<TASK-ID>-<short-slug>` | `chore/TASK-002-init-spec` |

## 2. Task Lifecycle

### Step 1: Create task artifact

```text
artifacts/tasks/TASK-XXX-short-slug.md
```

Status: `todo`

### Step 2: Update STATE.md

```markdown
## Current Task

- ID: TASK-XXX
- Status: in_progress
- Branch: feature/TASK-XXX-short-slug
```

### Step 3: Create branch

```bash
git checkout main
git pull origin main
git checkout -b feature/TASK-XXX-short-slug
```

### Step 4: Execute work

- Analyst: gather requirements, create artifacts
- Developer: implement code, architecture, API
- Tester: write tests, generate reports

### Step 5: Verify locally

```bash
make verify
```

### Step 6: Push and create MR

```bash
git push -u origin feature/TASK-XXX-short-slug
```

Create Merge Request in GitLab using template: `.gitlab/merge_request_templates/default.md`

### Step 7: Wait for CI

Pipeline must pass all stages:

- lint
- test
- build
- security
- docs

### Step 8: Get review

Minimum 1 maintainer approval required.

### Step 9: Merge

Merge only when:

- CI pipeline: passed
- Unit tests: passed
- Integration tests: passed (if required)
- E2E tests: passed (if user-facing)
- Security scan: no critical/high findings
- Coverage: meets thresholds
- Documentation: updated
- MR: approved

### Step 10: Close task

Update artifacts:

```text
artifacts/tasks/TASK-XXX-short-slug.md → status: done
artifacts/INDEX.md → move to Done section
STATE.md → update
CHANGELOG.md → add entry if significant
```

## 3. Conventional Commits

```text
feat(scope): message
fix(scope): message
test(scope): message
docs(scope): message
chore(scope): message
infra(scope): message
```

Examples:

```bash
git commit -m "feat(auth): add JWT login endpoint"
git commit -m "test(auth): add unit tests for JwtService"
git commit -m "docs(auth): update API documentation"
```

## 4. Labels

| Label | Meaning |
|---|---|
| `type:feature` | New feature |
| `type:bug` | Bug fix |
| `type:infra` | Infrastructure |
| `type:docs` | Documentation |
| `type:test` | Tests |
| `priority:high` | High priority |
| `status:todo` | To do |
| `status:in-progress` | In progress |
| `status:review` | Under review |
| `status:done` | Done |
| `status:blocked` | Blocked |

## 5. Issue Naming

```text
[TASK-001] Auth login endpoint
[BUG-014] Token refresh race condition
[INFRA-007] Add Terraform ECS module
[DOCS-009] Generate API documentation
```
