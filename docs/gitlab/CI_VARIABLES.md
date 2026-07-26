# GitLab CI Variables Guide

## 1. Required CI Variables

Go to: Settings → CI/CD → Variables

### Authentication

| Variable | Type | Protected | Description |
|---|---|---|---|
| `GITLAB_TOKEN` | File | Yes | Personal Access Token with api, read_repository, write_repository scopes |
| `GITLAB_URL` | Variable | No | GitLab instance URL (e.g., http://gitlab.local:8929) |

### Docker Registry

| Variable | Type | Protected | Description |
|---|---|---|---|
| `CI_REGISTRY` | Variable | Yes | Docker registry URL |
| `CI_REGISTRY_USER` | Variable | Yes | Registry username |
| `CI_REGISTRY_PASSWORD` | File | Yes | Registry password |

### Infrastructure

| Variable | Type | Protected | Description |
|---|---|---|---|
| `TF_STATE_BUCKET` | Variable | Yes | Terraform state storage bucket |
| `TF_STATE_KEY` | Variable | Yes | Terraform state file key |
| `ANSIBLE_VAULT_PASSWORD` | File | Yes | Ansible vault password |

## 2. Variable Types

### Variable (text)

For non-sensitive values:

- `GITLAB_URL`
- `TF_STATE_KEY`
- `NODE_ENV`

### File

For secrets and sensitive data:

- `GITLAB_TOKEN`
- `CI_REGISTRY_PASSWORD`
- `ANSIBLE_VAULT_PASSWORD`

### Protected

Only available in protected branches/tags:

- All secrets should be protected

### Masked

Values hidden in CI logs:

- All tokens and passwords should be masked

## 3. Environment-Specific Variables

### Stage

| Variable | Value |
|---|---|
| `APP_ENV` | stage |
| `DB_HOST` | stage-db.internal |
| `REDIS_URL` | redis://stage-redis:6379 |

### Production

| Variable | Value |
|---|---|
| `APP_ENV` | production |
| `DB_HOST` | prod-db.internal |
| `REDIS_URL` | redis://prod-redis:6379 |

## 4. Security Best Practices

1. Never commit secrets to Git
2. Use File type for all secrets
3. Enable Protected and Masked flags
4. Rotate tokens regularly
5. Use GitLab Secret Detection in CI
6. Review access tokens periodically

## 5. .env Files

Use `.env.local` for local development:

```bash
DB_HOST=localhost
DB_PORT=5432
DB_USER=app_user
DB_PASSWORD=change_me
REDIS_URL=redis://localhost:6379
```

Add to `.gitignore`:

```gitignore
**/.env
**/.env.*
!/.env.example
```

Create `.env.example` with placeholder values:

```bash
DB_HOST=localhost
DB_PORT=5432
DB_USER=app_user
DB_PASSWORD=change_me
REDIS_URL=redis://localhost:6379
```
