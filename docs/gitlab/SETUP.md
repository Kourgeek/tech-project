# GitLab Setup Guide

## 1. Local GitLab Installation

### 1.1. Prerequisites

- Docker and Docker Compose installed
- At least 8GB RAM available
- 2 CPU cores minimum

### 1.2. Start GitLab

```bash
make gitlab-up
```

Or manually:

```bash
cd infra/docker/gitlab
docker compose up -d
```

### 1.3. Access GitLab

Open in browser:

```
http://localhost:8929
```

Or with hosts entry:

```
http://gitlab.local:8929
```

### 1.4. Initial Login

- Username: `root`
- Password: `ChangeMeStrongPassword123!` (or set during first run)

### 1.5. First-time Setup

1. Change root password
2. Create group: `workspace`
3. Create project: `project-root` (or your project name)
4. Generate Personal Access Token:
   - User Settings → Access Tokens
   - Scopes: `api`, `read_repository`, `write_repository`
5. Save token securely (never commit to Git)

## 2. Connect Project

```bash
git init
git add .
git commit -m "chore: initialize project workspace"
git remote add origin http://gitlab.local/workspace/project-root.git
git push -u origin main
```

## 3. Branch Protection

In GitLab: Settings → Repository → Protected branches

For `main`:

| Setting | Value |
|---|---|
| Allowed to push | No one |
| Allowed to merge | Maintainers |
| Merge checks | Pipeline must succeed |
| Require approval | Yes, minimum 1 |

Additional recommended settings:

- Disallow force push
- Disallow deletion of main
- Require resolved discussions before merge
- Require successful CI pipeline

## 4. Stop GitLab

```bash
make gitlab-down
```

Or manually:

```bash
cd infra/docker/gitlab
docker compose down
```
