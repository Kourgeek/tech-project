# Ansible

## Structure

- `inventories/` — inventory files per environment
- `playbooks/` — main playbooks
- `roles/` — reusable roles
- `group_vars/` — group variables

## Usage

```bash
ansible-playbook -i inventories/stage playbooks/deploy.yml
```
