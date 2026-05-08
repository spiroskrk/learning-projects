# TASK-02 — Tokenization

## Goal:
Convert raw input text into structured tokens that later transformation stages can process reliably.

## Scope
- Identify word tokens  
- Identify command tokens such as `(up)`, `(low)`, `(cap)`, `(hex)`, `(bin)` and forms like `(up, 2)`  
- Identify punctuation groups as `.`, `.`, `,`, `!`, `?`, `:`, `;`, `...`, `!?`, `!!!`
- Identify quote delimiters `'`
- Treat `'` as an apostrophe when it apperas between two alphabetic characters

## Out of Scope
- Applying transformations
- Reconstructing final output
- Validating malformed commands beyond recognizing their token shape
- Nested quote handling

## Acceptance Criteria
- The tokenizer correctly distinguishes words, commands, punctuation groups and delimiters
- Apostrophes inside words remain part of the word token
- Consecutive punctuation marks are grouped into one punctuation token
- Commands can be recognized as separate tokens
- Tokenization preserves the original word order

## Tests
- `don't stop`
- `' hello '`
- `hey !!!`
- `go (up)`
- `wait ... what !?`

## Dependacies
- TASK-01

## Notes for Implementation
- Prefer a character-by-character scanner over split-by-split logic
- Keep token representation simple and reusable