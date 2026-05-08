# TASK-05 — Punctuation Normalization

## Goal
Apply punctuation spacing and attachment rules so punctuation appears in the correct final position.

## Scope
- Support punctuation marks: `.`, `,`, `!`, `?`, `:`, `;`
- Support punctuation groups such as `...`, `!?`, `!!!`
- Ensure punctuation attaches to the previous text token with no space before it
- Ensure exactly one space after punctuation unless it is at the end of the text

## Out of Scope
- Word transformations `(up)`, `(low)`, `(cap)`
- Number conversions `(hex)`, `(bin)`
- Quote pairing
- Article handling
- Full final rendering beyond punctuation behavior

## Acceptance Criteria
- There is no space before punctuation tokens
- There is exactly one space after punctuation tokens unless punctuation is at the end of the text
- Punctuation groups remain grouped as one unit
- Punctuation rules are applied left to right
- Punctuation tokens do not merge with surrounding text incorrectly

## Tests
- `Hello , world !` → `Hello, world!`
- `I was thinking ... You were right !?` → `I was thinking... You were right!?`
- `Don not be sad ,because sad backwards is das .` → `Don not be sad, because sad backwards is das.`
- `Hey !` → `Hey!`

## Dependencies
- TASK-02 — Tokenization

## Notes for Implementation
- Operate on punctuation tokens, not raw string replacement
- Punctuation grouping should already be handled by tokenization
- Keep punctuation logic separate from quote and article logic