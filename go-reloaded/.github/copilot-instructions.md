# go-reloaded repo instructions

This repository is for the Zone01 Athens project "go-reloaded".

## Project rules
- Use Go only
- Use the standard library only
- Follow docs/prd.md as the main specification
- Follow docs/golden-tests.md as the exact expected behavior
- Do not add features that are not defined in the PRD
- Prefer simple, testable solutions over clever ones
- Preserve exact output formatting

## Workflow
- Read the relevant task file in docs/tasks/ before making changes
- Implement one task at a time
- Keep diffs small
- Do not refactor unrelated code
- When uncertain, prefer the behavior explicitly defined in the PRD

## Code expectations
- Keep functions small and focused
- Use clear names
- Avoid premature abstraction
- Handle file errors clearly
- Do not introduce third-party packages

## Testing mindset
- Check changes against the official audit cases
- Check changes against extra golden tests
- Do not claim a task is complete unless its acceptance criteria are met

## Code organization
- Keep main.go minimal
- Put implementation logic in the engine/ folder
- Use package engine for files inside engine/
- main.go should import goreloaded/engine
- Do not place core logic directly in main.go
- Do not use a generic utils package name