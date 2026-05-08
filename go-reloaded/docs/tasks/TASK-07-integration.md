# TASK-07 — Integration

## Goal
Integrate all processing stages into one complete pipeline and verify that the final output matches all required audit and golden test cases exactly.

## Scope
- Connect tokenization, transformations, normalization, and rendering into one end-to-end flow
- Process raw input text into final output text
- Verify the full program behavior against all official audit cases
- Verify the full program behavior against all extra golden tests

## Out of Scope
- Adding new transformation rules
- Refactoring unrelated code unless necessary for integration
- Extending the project beyond the PRD
- Performance optimization for very large files

## Acceptance Criteria
- The full pipeline processes input text correctly from start to finish
- The final rendered output matches the expected result exactly
- All 4 official audit cases pass
- All extra golden tests pass
- Output comparison is character-for-character exact
- Previously implemented stages work together without breaking earlier behavior

## Tests
- All official audit cases from docs/golden-tests.md
- All extra golden tests from docs/golden-tests.md
- Optional: focused regression tests for earlier tasks if integration introduces failures

## Dependencies
- TASK-01 — CLI & File Handling
- TASK-02 — Tokenization
- TASK-03 — Case Transformations
- TASK-04 — Number Conversions
- TASK-05 — Punctuation Normalization
- TASK-06 — Quotes & Articles

## Notes for Implementation
- Prefer integrating through one high-level processing function
- Keep the order of processing stages consistent with the PRD
- Use tests to verify behavior instead of relying on manual inspection
- Do not change project scope during integration