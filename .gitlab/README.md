# GitLab Templates

- `issue_templates/` — Issue templates for tasks, bugs, infrastructure
- `merge_request_templates/` — MR templates
- `ci/` — CI pipeline fragments (lint, test, security, docker, terraform, docs)

Include in `.gitlab-ci.yml`:

```yaml
include:
  - local: .gitlab/ci/lint.gitlab-ci.yml
  - local: .gitlab/ci/test.gitlab-ci.yml
  - local: .gitlab/ci/security.gitlab-ci.yml
  - local: .gitlab/ci/docker.gitlab-ci.yml
  - local: .gitlab/ci/terraform.gitlab-ci.yml
  - local: .gitlab/ci/docs.gitlab-ci.yml
```
