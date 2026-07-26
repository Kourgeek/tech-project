# Terraform Modules

Each module should contain:

- `main.tf` — main resources
- `variables.tf` — input variables
- `outputs.tf` — output values
- `README.md` — module documentation
- `module.yaml` — module metadata

## Module metadata (module.yaml)

```yaml
module:
  name: module-name
  type: terraform
  version: 0.1.0
  status: draft

owners:
  - andre
```
