# TASK-03 — Case Transformations

## Goal
Apply case transformation commands to the correct previous text token(s).

## Scope
- Support `(up)`, `(low)`, `(cap)`
- Support `(up, N)`, `(low, N)`, `(cap, N)`
- Apply transformations to previous text tokens only
- Remove case command tokens after execution

## Out of Scope
- Number conversions `(hex)` and `(bin)`
- Punctuation normalization
- Quote handling
- Article handling
- Final rendering

## Acceptance Criteria
- `(up)` transforms the previous text token to uppercase
- `(low)` transforms the previous text token to lowercase
- `(cap)` transforms the previous text token to capitalized form
- `(up, N)`, `(low, N)`, `(cap, N)` apply to the previous `N` text tokens
- Case command tokens are removed after execution
- Commands are applied left to right
- If `N` is greater than the available previous text tokens, apply the transformation to all available previous text tokens
- If there is no previous text token, the command is ignored

## Tests
- `go (up)` → `GO`
- `SHOUTING (low)` → `shouting`
- `bridge (cap)` → `Bridge`
- `we are here (up, 2)` → `we ARE HERE`
- `harold wilson (cap, 2)` → `Harold Wilson`
- `(up) hello` → `hello`

## Dependencies
- TASK-02 — Tokenization

## Notes for Implementation
- Operate on tokens, not raw strings
- Apply only to text tokens
- Do not mix this task with rendering or punctuation logic