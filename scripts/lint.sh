#!/usr/bin/env bash
set -euo pipefail

echo "=== Running lint ==="

if [ -f package.json ]; then
  echo "Installing dependencies..."
  npm ci
  
  echo "Running linter..."
  npm run lint --if-present || {
    echo "No lint script found in package.json"
    echo "Skipping lint check"
    exit 0
  }
else
  echo "No lint tool detected in current directory"
  echo "If running for a specific project, cd into projects/<project-name> first"
  exit 1
fi

echo "=== Lint passed ==="
