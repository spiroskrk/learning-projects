# PRD — go-reloaded

---

## 1. Problem Statement

This tool reads text from an input .txt file, applies the project's transformation rules,
and writes the transformed result to an output .txt file.

---

## 2. CLI Contract

- Command: go run main.go `inputFile` `outputFile`
- The program expects exactly 2 arguments.
- If arguments are missing or too many are provided,
  the program  prints the error message `The program needs 2 arguments only.` to standard output and exits.
- If the input file does not exist or cannot be read,
  the program prints the error message `A valid input file was not found.` to standard output and exits.
- If the output file cannot be created or written,
  the program prints the error message `The output file could not be created or written.` to standard output and exits.
- The program is non-interactive: it does not prompt
  the user for new input.
- If the output file exists it should be overwritten.
- If the input file is empty, the output file will also be empty.

---

## 3. Transformation Functions

Commands convert the previous word, or previous N words.
- If no previous word exists, the command is ignored.
- Commands are applied left to right.
- Commands are case-sensitive.

### 3.1 Number Conversions
The implementation assumes valid numeric input (invalid values are out of scope)
- `(hex)`: convert the previous word from hexadecimal to decimal  
  Example: `1E (hex)` -> `30`
- `(bin)`: convert the previous word from binary to decimal  
  Example: `10 (bin)` -> `2`
For invalid numeric conversions (e.g., non-hex characters in (hex)), insert '(Invalid conversion)' next to the command.

### 3.2 Case Transformations

- `(up)`, `(low)`, `(cap)`: apply to the previous word
  - command (up) -> transform the word to uppercase  
    Example: `go (up)` -> `GO`
  - command (low) -> transform the word to lowercase  
    Example: `go (low)` -> `go`
  - command (cap) -> capitalize only the first letter  
    Example: `go (cap)` -> `Go`
- `(up, N)`, `(low, N)`, `(cap, N)`: apply these functions to the previous N words
    - If N is greater than the number of available previous words,
    the transformation is applied to all available previous words
    - When a malformed command is used, in the output text, right next to the command
      insert the message `(The command is invalid)`, including cases where N is 0 or negative.
      Commands with syntax errors (e.g., too many parameters, invalid parameter formats) 
      are also detected and replaced with `(This command is invalid.)`.  
    
  Example: `so exciting (up, 2)` -> `SO EXCITING`

### 3.3 Punctuation

- `. , ! ? : ;` attach to the previous word, space after (unless end of text or at start of input)
- Punctuation groups like `...` or `!?` stay grouped. When empty spaces are found between them they are removed and treated as one punctuation point.  
Example 1: "Hello ,world ! " -> "Hello, world!"  
Example 2: "Hey ! ! !!" -> "Hey!!!!"  
Example 3: "Hey ! " -> "Hey!"  
Punctuation normalization rules are applied inside quoted text.

### 3.4 Quotes

- `'` characters are interpreted as quote delimiters and paired from left to right.
  The 1st quote pair with the 2nd, the 3rd with the 4th and so on.
  Spaces immediately inside each quote pair are removed
- If there is a `'` between two alphabetic characters (A-Z and a-z), it is treated as a part of the word (apostrophe), not as a quote.
- If an odd number of quote delimiters is present, pairing is still applied from left to right, and any remaining unpaired quote is left unchanged. This avoids introducing undefined behavior while keeping processing deterministic.  

Example 1: ' GO ' -> 'GO'  
Example 2: ' how are you ? ' -> 'how are you?'  

### 3.5 Articles

- `a` becomes `an` before a vowel (`a, e, i, o, u`) or `h`  
Each instance of a single `a` will change to `an` if the next word starts with a vowel or `h`.  
Each instance of a single `an` will change to `a`  if the next word starts with a consonant.  
  
Example: `A apple` -> `An apple`  
Example: `A hour ago` -> `An hour ago`  
Example: `An table` -> `A table`  

### 3.6 Empty Spaces Handling

- More than one adjacent empty spaces will be removed.
- Multiple new line commands will not be changed.
- Files consisting only of whitespace or punctuation are handled by preserving newlines and applying punctuation grouping.

### 3.7 Limitations

- Emoticons (e.g., :-) , :D) are not handled and may be incorrectly processed as separate punctuation marks and text.
- **Command syntax**: Commands with internal spaces (e.g., `( up )`, `(hex )`) are not supported. Commands must have no spaces between parentheses and keywords.

### 3.8 Non-Goals

The following edge cases are explicitly out of scope and will not be handled:

- **Files containing only whitespace**: Input files consisting entirely of spaces, tabs, or newlines will produce empty output. This behavior is acceptable and will not be changed.

## 4. Acceptance Criteria

The following are testable scenarios with input and expected output. The program must pass all to be considered complete.

### 4.1 Basic Transformations
- Input: `hello (up)`
  Output: `HELLO`
- Input: `WORLD (low)`
  Output: `world`
- Input: `go (cap)`
  Output: `Go`
- Input: `1E (hex)`
  Output: `30`
- Input: `10 (bin)`
  Output: `2`

### 4.2 Multi-Word Transformations
- Input: `so exciting (up, 2)`
  Output: `SO EXCITING`
- Input: `HELLO WORLD (low, 1)`
  Output: `HELLO world`

### 4.3 Punctuation
- Input: `Hello , world !`
  Output: `Hello, world!`
- Input: `Hey ! ! !!`
  Output: `Hey!!!!`

### 4.4 Quotes
- Input: `' GO '`
  Output: `'GO'`
- Input: `' how are you ? '`
  Output: `'how are you?'`

### 4.5 Articles
- Input: `a apple`
  Output: `an apple`
- Input: `an table`
  Output: `a table`

### 4.6 Edge Cases
- Input: `(up)` (no previous word)
  Output: `(up)`
- Input: `word (up, 0)`
  Output: `word (This command is invalid. N should be a positive number.)`
- Input: `1G (hex)` (invalid hex)
  Output: `1G (Invalid conversion)`
- Input: `Hello ' world ' !`
  Output: `Hello 'world'!` (punctuation not applied inside quotes)
- Input: `a` (single word, no next)
  Output: `a` (no change)

### 4.7 Whitespace
- Input: `hello   world`
  Output: `hello world`
- Input: `hello\n\nworld`
  Output: `hello\n\nworld` (newlines preserved)


---

### Audit Cases

- [ ] Audit case 1
Input: If I make you BREAKFAST IN BED (low, 3) just say thank you instead of: how (cap) did you get in my house (up, 2) ?
Output: If I make you breakfast in bed just say thank you instead of: How did you get in MY HOUSE?

- [ ] Audit case 2
Input: I have to pack 101 (bin) outfits. Packed 1a (hex) just to be sure
Output: I have to pack 5 outfits. Packed 26 just to be sure

- [ ] Audit case 3
Input: Don not be sad ,because sad backwards is das . And das not good
Output: Don not be sad, because sad backwards is das. And das not good
- [ ] Audit case 4
Input: harold wilson (cap, 2) : ' I am a optimist ,but a optimist who carries a raincoat . '
Output: Harold Wilson: 'I am an optimist, but an optimist who carries a raincoat.'

- [ ] Audit case 5
Input: go (up)
Output: GO

- [ ] Audit case 6
Input: SHOUTING (low)
Output: shouting

- [ ] Audit case 7
Input: Hello , world !
Output: Hello, world!

- [ ] Audit case 8
Input: I'm here ,and you're late !
Output: I'm here, and you're late!

- [ ] Audit case 9
Input: (up) hello
Output: hello


### Extra Golden Tests

- - [ ] Extra test 1
Input:  I was thinking ... You were right !?
Output: I was thinking... You were right!?

- - [ ] Extra test 2
Input:  She said : ' hello world '
Output: She said: 'hello world'

- - [ ] Extra test 3
Input:  It was a amazing day and a honest mistake
Output: It was an amazing day and an honest mistake

- - [ ] Extra test 4
Input:  we are learning go now (up, 3)
Output: we are LEARNING GO NOW

---


## 5. Implementation Notes

- **Architecture**: Simple CLI program using Go standard library. Read entire input file into memory, process as string, write to output.
- **Parsing**: Split input into tokens (words, punctuation, commands). Commands are in parentheses, e.g., `(up)`. Process sequentially, applying transformations to preceding words.
- **Order**: Apply all rules in sequence: quotes, punctuation, articles, case/number conversions, whitespace.
- **Data Structures**: Use slices for words/tokens. Use strings.Builder for output construction.
- **Error Handling**: As specified in CLI Contract. For transformation errors, insert messages inline.
- **Testing**: Use table-driven tests with the acceptance criteria examples.

## 6. Task Decomposition

1. **CLI Setup**: Parse arguments, validate files, handle errors.
2. **File Reading**: Read input file content.
3. **Text Processing**: Implement each transformation function.
4. **Output Writing**: Write transformed text to output file.
5. **Testing**: Create unit tests for each function and integration tests for full scenarios.

## 7. Non-Goals

- The program does not support nested quotes.
- Only single quotes ' are processed specially. Double quotes " and backticks are not normalized.
- Only apostrophes between alphabetic characters are supported. Leading or trailing apostrophes (e.g., 'twas, students') are not specially handled.
- No support for other file encodings beyond plain text.
- No interactive mode or additional CLI options.
- The program does not attempt to fully parse natural languaeg grammar.
- Performance optimization for very large files is not a priority.
- Defensive recovery for malformed input is not a priority.


## 6. Architecture

- We choose: Pipeline
- Because: The program performs a sequence of deterministic text transformations.
  1. Read input
  2. Identify meaningful elemets (words, commands, punctuation, quotes)
  3. Apply transformation rules
  4. Reconstruct final text

**Library approach**
Standard library only will be used, favoring simplicity and no external dependencies.
Tradeoffs: Limited to built-in packages (e.g., os, bufio, strings), which is fine for file I/O and string manipulation but may require manual parsing for complex rules.

  A pipeline fits this model because:
  - Each stage has a single responsibility
  - Transformations are applied in a controlled order
  - Each phase can be tested independently
  - The design aligns with the project goal: clear rule application, not complex parsing
- Tradeoffs we accept:
  - Pipeline depends on correct tokenization
    If tokens are incorrect, later stages may fail.
  - Order of transformations matters
    Some rules depend on earlier normalization decisions.
  - Limited handling of malformed input
    The system assumes valid input according to the project specification.
  - Not a full parser
    We do not support complex grammar features (e.g. nested quotes).

**Design Decision**
We do not implement a full FSM-based parser because:

The problem is primarily transformation-based, not state-driven
FSM would increase complexity without clear benefit
A pipeline is easier to test, debug, and explain during audit

However, simple state-based logic may be used internally during tokenization if needed.

**Sketch:**

[Read File]  
      ↓  
[Tokenize Input]  
      ↓  
[Apply Command Transformations]  
  (hex, bin, up, low, cap, N variants)  
      ↓  
[Normalize Text]  
  (punctuation, quotes, articles)  
      ↓  
[Render Output]  
      ↓  
[Write File]  
  
---

## 7. Milestones

3-5 milestones, each testable:  

1. CLI and file handling work correctly  
    The program accepts exactly 2 arguments, reads the input file, handles file errors, and writes   output to the target file.  
2. Tokenization is stable  
    The input text can be separated into words, commands, punctuation groups and quote tokens in a way   tha later stages can use reliably.  
3. Transformation rules work on tokens  
    Number conversion and case transformation commands are applied correctly and command tokens are   removed afer execution.  
4. Normalization and final rendering, pass all golden tests  
    Punctuation, quotes and article rules are applied correctly, and the final output matches all audit  cases and extra golden tests excactly.  

---

## 8. Risks / Open Questions

- The exact order of some transformations may affect output, especially around punctuation, quotes and  article correction.  
- The definition of a "word" must stay consistent across case transformations, number conversion and   article handling.  
- Some malformed inputs are not defined by the subject, so scope boundaries myst remain explicit.  
- If punctuation normalization is too aggressive, it may incorrectly merge characters that should stay   separate.  
