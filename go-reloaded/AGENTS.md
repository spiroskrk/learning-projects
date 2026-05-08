# AGENTS.md

## Purpose
Build the go-reloaded CLI tool according to docs/prd.md.

## Priorities
1. Exact behavior
2. Simplicity
3. Testability
4. Small implementation steps

## Constraints
- Standard library only
- No extra features outside the PRD unless explicitly requested
- One task at a time
- Use the task files in docs/tasks/ as implementation checkpoints

## Decision policy
- If behavior is defined in the PRD, follow it exactly
- If behavior is out of scope in the PRD, do not implement it
- If a change would increase complexity without helping the current task, avoid it