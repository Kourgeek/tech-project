#!/usr/bin/env bash
set -euo pipefail

echo "=== Stopping GitLab ==="
cd infra/docker/gitlab
docker compose down
echo "GitLab stopped."
