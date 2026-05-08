# go-reloaded

[![Go Version](https://img.shields.io/badge/go-1.x-blue)](https://golang.org/)
[![License](https://img.shields.io/badge/license-Zone01-green)](https://zone01.com/)

A Go CLI tool that reads text from an input file, applies transformation rules, and writes the result to an output file according to the PRD specification.

## Installation

### Prerequisites
- Go 1.x or later

### Build
```bash
git clone <repository-url>
cd go-reloaded
go build -o goreloaded main.go
```

### Verify Installation
```bash
./goreloaded
# Output: The program needs 2 arguments only.
```

## Usage

```bash
go run main.go input.txt output.txt
```

- `input.txt`: Source text file to transform
- `output.txt`: Destination file for transformed output
- Both files must be readable/writable text files

## CLI Contract

### Arguments
- Requires exactly 2 arguments: input file and output file
- Files are overwritten if they exist

### Error Messages
- Missing arguments: `"The program needs 2 arguments only."`
- Input file not found: `"A valid input file was not found."`
- Output file creation error: `"The output file could not be created or written."`

### Exit Behavior
- Success: Exit code 0, output file created
- Error: Exit code 1, error message printed to stdout

## Supported Transformations

The tool applies transformations in this order:
1. Invalid command detection
2. Number conversions
3. Case transformations
4. Punctuation normalization
5. Quote processing
6. Article corrections
7. Space normalization

### Case Transformations
- `(up)`: Convert previous word to uppercase
- `(low)`: Convert previous word to lowercase
- `(cap)`: Capitalize first letter of previous word
- `(up, N)`: Apply uppercase to previous N words
- `(low, N)`: Apply lowercase to previous N words
- `(cap, N)`: Apply capitalization to previous N words

### Number Conversions
- `(hex)`: Convert previous word from hexadecimal to decimal
- `(bin)`: Convert previous word from binary to decimal

### Punctuation
- `. , ! ? : ;` attach to previous word
- Space added after punctuation (unless at end of text or start of input)
- Consecutive punctuation marks stay grouped

### Quotes
- `'` characters interpreted as quote delimiters
- Paired from left to right, spaces inside pairs removed
- Unpaired quotes remain unchanged

### Articles
- `a` → `an` before vowels (a, e, i, o, u) or 'h'
- `an` → `a` before consonants
- Case-preserving transformations

## Examples

### Basic Transformations
```bash
# Input: hello (up)
# Output: HELLO

# Input: WORLD (low)
# Output: world

# Input: go (cap)
# Output: Go

# Input: 1E (hex)
# Output: 30

# Input: 10 (bin)
# Output: 2
```

### Multi-Word Transformations
```bash
# Input: so exciting (up, 2)
# Output: SO EXCITING

# Input: HELLO WORLD (low, 1)
# Output: HELLO world
```

### Punctuation
```bash
# Input: Hello , world !
# Output: Hello, world!

# Input: Hey ! ! !!
# Output: Hey!!!!

# Input: Hello .
# Output: Hello.
```

### Quotes
```bash
# Input: ' GO '
# Output: 'GO'

# Input: ' how are you ? '
# Output: 'how are you?'
```

### Articles
```bash
# Input: a apple
# Output: an apple

# Input: an table
# Output: a table
```

### Audit Case Examples

#### Case 1: Complex Multi-Rule
```
Input: If I make you BREAKFAST IN BED (low, 3) just say thank you instead of: how (cap) did you get in my house (up, 2) ?
Output: If I make you breakfast in bed just say thank you instead of: How did you get in MY HOUSE?
```

#### Case 2: Number Conversions
```
Input: I have to pack 101 (bin) outfits. Packed 1a (hex) just to be sure
Output: I have to pack 5 outfits. Packed 26 just to be sure
```

#### Case 3: Punctuation
```
Input: Don not be sad ,because sad backwards is das . And das not good
Output: Don not be sad, because sad backwards is das. And das not good
```

#### Case 4: Quotes and Articles
```
Input: harold wilson (cap, 2) : ' I am a optimist ,but a optimist who carries a raincoat . '
Output: Harold Wilson: 'I am an optimist, but an optimist who carries a raincoat.'
```

## Error Handling & Edge Cases

### Invalid Commands
- Malformed syntax: `(up, 1, 2)` → `(This command is invalid.)`
- Invalid N parameter: `(up, 0)` → `(This command is invalid. N should be a positive number.)`
- Unknown commands: `(unknown)` → `(This command is invalid.)`

### Invalid Number Conversions
- Non-hex digits: `1G (hex)` → `1G (Invalid conversion)`
- Non-binary digits: `102 (bin)` → `102 (Invalid conversion)`

### File Handling
- Empty input file produces empty output
- Commands with no previous word are ignored
- Invalid N > available words applies to all available words

## Project Structure

```
go-reloaded/
├── .github/
│   ├── agents/
│   │   └── prd_review_agent.agent.md
│   └── copilot-instructions.md
├── AGENTS.md
├── README.md
├── audit-report-akasapid.txt
├── docs/
│   ├── golden-tests.md
│   ├── prd.md
│   └── tasks/
│       ├── TASK-01-cli-file-handling.md
│       ├── TASK-02-tokenization.md
│       ├── TASK-03-case-transformations.md
│       ├── TASK-04-number-conversions.md
│       ├── TASK-05-punctuation.md
│       ├── TASK-06-quotes-articles.md
│       └── TASK-07-integration.md
├── engine/
│   ├── cli.go
│   ├── fileio.go
│   ├── integration_test.go
│   ├── processor.go
│   ├── punctuation_test.go
│   ├── quotes_articles_test.go
│   ├── tokenizer.go
│   ├── tokenizer_test.go
│   ├── transform_case_test.go
│   └── transform_number_test.go
├── go.mod
├── input.txt
└── main.go
```

### Architecture
- **Pipeline-based**: Sequential transformation stages
- **Token-driven**: Text processed as structured tokens
- **Error-resilient**: Invalid input replaced with error messages
- **Standard library**: No external dependencies

## Limitations & Non-Goals

### Command Syntax
- Commands with internal spaces are not supported: `( up )`, `(hex )`
- Commands must have compact syntax: `(up)`, `(hex)`

### File Types
- Only text files supported
- Binary files not handled

### Emoticons
- Emoticons (e.g., `:-)`, `:D`) may be incorrectly processed as punctuation

### Edge Cases
- Files containing only whitespace produce empty output
- Multi-line handling treats newlines as regular whitespace

## Testing

### Run Tests
```bash
go test ./engine
```

### Test Coverage
- Unit tests for each transformation function
- Integration tests for full pipeline
- Audit case validation
- Edge case handling

## References

- [PRD Specification](docs/prd.md) - Complete requirements
- [Go Documentation](https://golang.org/doc/) - Language reference
- [Zone01](https://zone01.com/) - Project context</content>
<parameter name="filePath">/home/skourou/z01-projects/cohort-imperative/go-reloaded/README.md