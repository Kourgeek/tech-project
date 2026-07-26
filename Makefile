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
