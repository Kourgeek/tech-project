#!/usr/bin/env bash
set -euo pipefail

echo "=== Running tests ==="

if [ -f package.json ]; then
  echo "Installing dependencies..."
  npm ci
  
  echo "Running tests..."
  npm run test --if-present
else
  echo "No test runner detected in current directory"
  echo "If running for a specific project, cd into projects/<project-name> first"
  exit 1
fi

echo "=== Tests passed ==="
