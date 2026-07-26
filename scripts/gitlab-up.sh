#!/usr/bin/env bash
set -euo pipefail

echo "=== Starting GitLab ==="
cd infra/docker/gitlab
docker compose up -d
echo "GitLab is available at http://localhost:8929"
echo "Wait 2-3 minutes for first startup..."
echo "Login: root"
