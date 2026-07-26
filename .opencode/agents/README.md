# OpenCode Agents

Project-specific agent configurations override global agents.

## Structure

Each agent file should contain:

```markdown
# Agent Name

## Identity

Who the agent is.

## Responsibilities

What the agent does.

## Input Contract

What the agent receives.

## Output Contract

What the agent produces.

## Decision Logic

How the agent makes decisions.

## Skills Required

Which skills the agent needs.

## Error Handling

How the agent handles errors.
```

## Naming Convention

```
<agent-name>.agent.md
```

## Priority

Project agents override global agents with the same name.

Global agents are located at:

```
C:\Users\andre\.config\opencode\agents\
```

## Adding a New Agent

1. Create `.opencode/agents/<name>.agent.md`
2. Follow the template above
3. Update this README
4. Update `SPECIFICATION_SDD.md` section 9 (Agent Registry)
