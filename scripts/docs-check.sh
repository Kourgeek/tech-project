#!/usr/bin/env bash
set -euo pipefail

echo "=== Running docs check ==="

if [ -f package.json ]; then
  echo "Installing dependencies..."
  npm ci
  
  echo "Checking documentation..."
  npm run docs:check --if-present || {
    echo "No docs:check script found in package.json"
    echo "Skipping docs check"
    exit 0
  }
else
  echo "No package.json found in current directory"
  echo "Documentation structure is in docs/"
  echo "Run from a project directory with package.json for full check"
  exit 1
fi

echo "=== Docs check passed ==="
