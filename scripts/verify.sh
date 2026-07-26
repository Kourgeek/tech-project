#!/usr/bin/env bash
set -euo pipefail

echo "=== Running full verification ==="

echo ""
echo "--- Lint ---"
./scripts/lint.sh

echo ""
echo "--- Tests ---"
./scripts/test.sh

echo ""
echo "--- Security ---"
./scripts/security-scan.sh

echo ""
echo "--- Docs ---"
./scripts/docs-check.sh

echo ""
echo "=== All checks passed ==="
