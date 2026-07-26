# OpenCode Skills

Project-specific skill configurations override global skills.

## Structure

Each skill file should contain:

```markdown
# Skill: <name>

## Metadata

- ID: SKL-XXX-NNN
- Version: 0.1.0
- Owner Agent: <agent-name>
- Shared: true/false

## Interface

input:
  <description>
output:
  <description>

## Quality Gates

- Gate 1
- Gate 2

## Examples

Example usage.

## Error Handling

How errors are handled.
```

## Naming Convention

```
<skill-name>.skill.md
```

## Priority

Project skills override global skills with the same name.

Global skills are located at:

```
C:\Users\andre\.config\opencode\skills\
```

## Skill Registry

See `SPECIFICATION_SDD.md` section 10 for the full skill registry.

## Adding a New Skill

1. Create `.opencode/skills/<name>.skill.md`
2. Follow the template above
3. Update this README
4. Update `SPECIFICATION_SDD.md` section 10 (Skill Registry)
