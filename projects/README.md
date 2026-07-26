# Projects

Application services and modules live here.

Each project is a standalone module with:

- `PROJECT.md` — project description
- `module.yaml` — module configuration and quality gates
- `src/` — source code
- `tests/` — test files
- `docs/` — project documentation
- `openapi/` — OpenAPI specifications (if applicable)
- `db/` — database migrations and scripts (if applicable)
- `scripts/` — project-specific scripts
- `artifacts/` — project-specific artifacts

## Adding a new project

```bash
mkdir -p projects/<project-name>/src
mkdir -p projects/<project-name>/tests
mkdir -p projects/<project-name>/docs
touch projects/<project-name>/PROJECT.md
touch projects/<project-name>/module.yaml
touch projects/<project-name>/README.md
```

Update `PROJECT_MAP.md` to register the new project.
