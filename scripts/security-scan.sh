#!/usr/bin/env bash
set -euo pipefail

echo "=== Running security scan ==="

if [ -f package.json ]; then
  echo "Running npm audit..."
  npm audit --production || {
    echo "Security audit found vulnerabilities"
    exit 1
  }
else
  echo "No package.json found in current directory"
  echo "If running for a specific project, cd into projects/<project-name> first"
  exit 1
fi

echo "=== Security scan passed ==="
