# TASK-04 — Number Conversions

## Goal
Apply number conversion commands to the correct previous text token and convert hexadecimal or binary values to decimal.

## Scope
- Support `(hex)` and `(bin)`
- Apply conversion only to the previous text token
- Replace the previous text token with its decimal representation
- Remove number conversion command tokens after execution

## Out of Scope
- Word transformations `(up)`, `(low)`, `(cap)`
- Multi-word number conversion commands such as `(hex, N)` or `(bin, N)`
- Punctuation normalization
- Quote handling
- Article handling
- Final rendering

## Acceptance Criteria
- `(hex)` converts the previous text token from hexadecimal to decimal
- `(bin)` converts the previous text token from binary to decimal
- Number conversion command tokens are removed after execution
- Commands are applied left to right
- If there is no previous text token, the command is ignored
- The implementation assumes valid project-style numeric input for these commands

## Tests
- `1E (hex)` → `30`
- `10 (bin)` → `2`
- `I have 101 (bin) outfits` → `I have 5 outfits`
- `Packed 1a (hex) just to be sure` → `Packed 26 just to be sure`
- `(hex) hello` → `hello`

## Dependencies
- TASK-02 — Tokenization

## Notes for Implementation
- Operate on tokens, not raw strings
- Apply only to text tokens
- Use base 16 for `(hex)` and base 2 for `(bin)`
- Store the converted result back as a decimal string
- Do not mix this task with rendering or punctuation logic