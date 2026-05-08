# TASK-06 — Quotes & Articles

## Goal
Apply quote normalization and article conversion rules to the token stream.

## Scope

### Quotes
- Pair quote delimiters `'` from left to right
- Remove spaces immediately inside each quote pair
- Treat `'` between two alphabetic characters as an apostrophe, not as a quote
- Leave unmatched quote delimiters unchanged

### Articles
- Convert `a` to `an` when the following text token starts with a vowel or `h`
- Preserve the original capitalization of the article

## Out of Scope
- Nested quotes
- Double quotes `"` and backticks
- Word transformations `(up)`, `(low)`, `(cap)`
- Number conversions `(hex)`, `(bin)`
- Punctuation grouping
- Full grammar correction beyond the PRD rule
- Final rendering beyond what is needed for these rules

## Acceptance Criteria

### Quotes
- Quote delimiters are paired left to right
- Spaces immediately inside each quote pair are removed
- Apostrophes inside words are not treated as quote delimiters
- If there is an odd number of quote delimiters, the final unpaired quote remains unchanged

### Articles
- `a` becomes `an` before a word starting with `a`, `e`, `i`, `o`, `u`, or `h`
- Capitalization is preserved
  - `a apple` → `an apple`
  - `A apple` → `An apple`

## Tests
- `' hello '` → `'hello'`
- `' how are you ? '` → `'how are you ?'`
- `don't stop` → `don't stop`
- `He said ' don't panic '` → `He said 'don't panic'`
- `a apple` → `an apple`
- `A honest man` → `An honest man`

## Dependencies
- TASK-02 — Tokenization
- TASK-05 — Punctuation Normalization

## Notes for Implementation
- Operate on tokens, not raw string replacement
- Keep quote handling separate from apostrophe handling
- Apply article conversion only when the next relevant token is a text token
- Do not attempt full natural-language grammar correction