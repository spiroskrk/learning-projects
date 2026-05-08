# TASK-01 — CLI & File Handling

## Goal
Implement CLI argument validation and file input/output handling.

## Scope
- Accept command-line arguments
- Require exactly 2 arguments: input file and output file
- Read the entire content of the input file
- Create or overwrite the output file
- Write content to the output file

## Out of Scope
- Any text transformation logic
- Tokenization or parsing
- Validation of transformation rules
- Formatting or normalization of text

## Acceptance Criteria
- The program exits with an error if the number of arguments is not exactly 2
- The program exits with an error if the input file does not exist or cannot be read
- The program creates or overwrites the output file successfully
- The program exits with an error if the output file cannot be created or written
- The program reads the full input file content without modification
- The program writes output content exactly as provided (no transformations yet)

## Tests

### Test 1 — valid files
Command:
go run main.go input.txt output.txt

Expected:
- Program runs without error
- output.txt is created (or overwritten)
- output.txt contains the same content as input.txt

---

### Test 2 — missing arguments
Command:
go run main.go input.txt

Expected:
- Program exits with error
- Error message is printed

---

### Test 3 — too many arguments
Command:
go run main.go input.txt output.txt extra.txt

Expected:
- Program exits with error
- Error message is printed

---

### Test 4 — input file does not exist
Command:
go run main.go missing.txt output.txt

Expected:
- Program exits with error
- Error message is printed

---

### Test 5 — output file cannot be created
Command:
(go run with invalid path or restricted location)

Expected:
- Program exits with error
- Error message is printed

## Dependencies
- None

## Notes for Implementation
- Keep logic simple and isolated
- Do not start implementing transformations
- Return early on errors