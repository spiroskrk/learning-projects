# PRD — ASCII ART

---

## 1. Problem Statement

ASCII-ART is a CLI program written in Go that:

Receives a string input (mandatory).        
Optionally receives a banner file.      
Outputs the input string as a multi-line ASCII graphic representation, using predefined banner templates.       
Each character in the input string is mapped to a corresponding ASCII pattern from the banner file, and the final output is constructed line-by-line.       
Each character in the input string is mapped to a corresponding ASCII pattern from the banner file, and the final output is constructed line-by-line.       

Supported input:
- Letters (a–z, A–Z)
- Numbers (0–9)
- Spaces
- Special characters (based on banner support)
- Newline sequences (\n)
Constraints:
- Each character is represented by 8 lines
- Banner files follow a fixed format (no modification required)

---

## 2. CLI Contract

The program operates in an interactive loop with the following flow:

- The program starts and prompts the user to input a string or type /exit to terminate.
- fter a valid string is entered, the user is prompted to select one of three banner files (standard.txt, shadow.txt, thinkertoy.txt) using numeric input.
- The program generates and prints the corresponding ASCII-art output.
- After printing, the program returns to the string input prompt.
- This cycle repeats continuously until the user types /exit at any prompt, which terminates the program.

---

## 3. ASCII-ART Functions

The program uses a mapping-based approach to handle banner files.       
Each banner is loaded once and converted into a lookup structure that allows fast and simple access to the ASCII-art representation of each character.

### 3.1 Banner Mapping

Each banner file contains all printable ASCII characters (from ASCII 32 `' '` to ASCII 126 `'~'`).

Each character:
- Has a height of **8 lines**
- Is separated by **one empty line**
- Occupies **9 lines total**

The program parses the banner file and builds a map:

```go
map[rune][]string
```

This map associates each character with its corresponding 8-line ASCII-art representation.

**Example:**

```go
banner['A'] = []string{
    "line1",
    "line2",
    "line3",
    "line4",
    "line5",
    "line6",
    "line7",
    "line8",
}
```

This allows constant-time access to any character’s ASCII-art block during rendering.

### 3.2 LoadBanner

```go
LoadBanner(path string) (map[rune][]string, error)
```

**Responsibility:**
- Read the selected banner file from disk
- Split its contents into lines
- Parse and map each ASCII character to its 8-line representation
- Return an error if the file cannot be read or is malformed

### 3.3 NormalizeInput

```go
NormalizeInput(input string) []string
```

**Responsibility:**
- Process the input string
- Split it into multiple lines using the `\n` delimiter
- Return a slice of strings, where each element represents one line to render

**Example:**

```text
"Hello\nThere" → ["Hello", "There"]
```

### 3.4 BuildASCII

```go
BuildASCII(lines []string, banner map[rune][]string) ([]string, error)
```

**Responsibility:**
- Convert normalized input into ASCII-art output

**Process:**
- For each input line:
  - Create 8 output rows
  - For each character in the line:
    - Retrieve its ASCII-art block from the banner map
    - Append each of the 8 rows horizontally
- Combine all processed lines into a final output slice

**Error handling:**
- If a character is not found in the banner map, return an error

### 3.5 PrintASCII

```go
PrintASCII(output []string)
```

**Responsibility:**
- Print the ASCII-art output line by line to standard output
- Ensure correct formatting (each row printed on a new line)
- Do not print any extra text

### 3.6 Processing Flow

```text
Input
→ NormalizeInput
→ LoadBanner
→ BuildASCII
→ PrintASCII
```

### 3.7 Design Rationale

- The banner is parsed once and reused, improving efficiency in the interactive loop
- The `map[rune][]string` structure provides fast lookup and clean rendering logic
- Responsibilities are clearly separated, making the code easier to test and maintain
- The rendering process is independent from file parsing, reducing coupling between components

### 3.8 Edge Cases

- Empty input → handled at CLI level  
- Multiple `\n` → produce empty ASCII-art blocks (blank lines)  
- Unsupported characters → return an error  
- Invalid banner file → return an error during loading  
---

## 4. Project file structure

```text
ascii-art/
│
├── main.go
│
├── internal/
│   ├── cli/
│   │   ├── cli.go
│   │   └── cli_test.go
│   │
│   ├── banner/
│   │   ├── loader.go
│   │   └── loader_test.go
│   │
│   ├── renderer/
│   │   ├── build.go
│   │   ├── normalize.go
│   │   └── renderer_test.go
│   │
│   └── output/
│       ├── print.go
│       └── print_test.go
│
├── banners/
│   ├── standard.txt
│   ├── shadow.txt
│   └── thinkertoy.txt
│
├── docs/
│   ├── prd.md
│   └── tasks/
│       ├── task01_cli.md
│       ├── task02_banner.md
│       ├── task03_renderer.md
│       └── task04_main.md
│
└── README.md
```
                
## 5. TASKS

### Task 01 — CLI Interactive Loop

Package: internal/cli

Goal:
Handle user interaction and keep the program running until the user exits.

Responsibilities:

- Start the interactive loop
- Prompt the user for a string
- Detect /exit
- Reject empty string input
- Prompt the user to select a banner file
- Accept only:
    - 1 → standard.txt
    - 2 → shadow.txt
    - 3 → thinkertoy.txt
- Repeat until the user exits

Files:

internal/cli/cli.go
internal/cli/cli_test.go


### Task 02 — Banner Loading and Mapping

Package: internal/banner

Goal:
Load the selected banner file and convert it into a character map.

Responsibilities:
- Read the banner file from disk
- Split the file into lines
- Map printable ASCII characters from 32 to 126
- Store each character as []string with 8 lines
- Return an error if the file is missing or malformed

Files:
internal/banner/loader.go
internal/banner/loader_test.go


### Task 03 — Input Normalization

Package: internal/renderer

Goal:
Prepare user input before rendering.

Responsibilities:
- Convert escaped newline sequences \n into separate input lines
- Preserve empty lines caused by multiple newlines
- Return []string

Example:
"Hello\n\nThere" → ["Hello", "", "There"]

Files:
internal/renderer/normalize.go
internal/renderer/renderer_test.go


### Task 04 — ASCII Renderer

Package: internal/renderer

Goal:
Build the final ASCII-art output from normalized input and banner map.

Responsibilities:
- Create 8 output rows for each input line
- For each character, retrieve its banner from map[rune][]string
- Append character rows horizontally
- Handle empty input lines correctly
- Return an error for unsupported characters

Files:
internal/renderer/build.go
internal/renderer/renderer_test.go


### Task 05 — Output Printing

Package: internal/output

Goal:
Print the generated ASCII-art rows.

Responsibilities:
- Print each output row on a new line
- Avoid extra messages
- Keep printing separate from rendering logic

Files:
internal/output/print.go
internal/output/print_test.go


### Task 06 — Main Program Integration

File: main.go

Goal:
Connect all packages into one working program.

Responsibilities:
- Start the CLI loop
- Receive user input and banner choice
- Load the selected banner
- Normalize input
- Build ASCII output
- Print the result
- Continue until the user exits

Files:
main.go


### Task 07 — Documentation

Goal:
Document how the program works and how to run it.

Responsibilities:
- Finalize README.md
- Finalize docs/prd.md
- Create task documentation files
- Include usage examples
- Include known limitations

Files:
README.md
docs/prd.md
docs/tasks/task01_cli.md
docs/tasks/task02_banner.md
docs/tasks/task03_renderer.md
docs/tasks/task04_main.md

Suggested Task Order
1. Banner Loading and Mapping
2. Input Normalization
3. ASCII Renderer
4. Output Printing
5. CLI Interactive Loop
6. Main Program Integration
7. Documentation

## 4. Non-Goals

- The program will not support multiple string arguments through the command line.
- The program will not support custom banner files outside the three provided files:
    - standard.txt
    - shadow.txt
    - thinkertoy.txt
- The program will not allow users to edit or modify banner files from inside the program.
- The program will not support arrow-key navigation for banner selection.
- The program will not support colored ASCII-art output.
- The program will not support exporting output to a file.
- The program will not support alignment options such as center, left, right, or justify.
- The program will not support resizing, scaling, or changing the height of ASCII-art characters.
- The program will not support non-printable ASCII characters.
- The program will not support Unicode characters outside the printable ASCII range.
- The program will not run as a web application or GUI application.

---

## 5. Acceptance Criteria

### 1. Functional Acceptance Criteria

These confirm the program does what the subject asks.

### Functional Acceptance Criteria

- [ ] The program starts with `go run .`
- [ ] The program prompts the user to input a string
- [ ] The program prompts the user to select one of three banner files
- [ ] The program accepts only `standard.txt`, `shadow.txt`, and `thinkertoy.txt`
- [ ] The program prints the input string as ASCII art using the selected banner
- [ ] The program supports letters, numbers, spaces, and printable special characters
- [ ] The program correctly handles `\n` inside the input string
- [ ] The program repeats the input flow after printing the output
- [ ] The program exits only when the user types `/exit`

## 2. Error Handling Criteria

These define what happens when input is wrong.

### Error Handling Acceptance Criteria

- [ ] Empty string input is rejected with `No valid string input`
- [ ] Invalid banner choice is rejected with `Invalid banner choice`
- [ ] Unsupported characters return a clear error message
- [ ] Missing or corrupted banner files return a clear error message
- [ ] After recoverable errors, the program continues running instead of crashing

## 3. Technical Acceptance Criteria

These check code quality.

### Technical Acceptance Criteria

- [ ] The project uses only standard Go packages
- [ ] The project follows the agreed file structure
- [ ] Banner files are parsed into `map[rune][]string`
- [ ] Rendering logic is separated from CLI logic
- [ ] Printing logic is separated from rendering logic
- [ ] No ASCII-art generation logic exists inside `main.go`
- [ ] Unit tests exist for banner loading, input normalization, rendering, and CLI validation

## 4. Output Correctness Criteria

These are the “golden tests”.

A golden test means:

Given this exact input, the output must exactly match the expected output.

### Output Correctness Acceptance Criteria

- [ ] Input `Hello` with `standard.txt` matches the expected audit output
- [ ] Input `Hello\nThere` with `standard.txt` matches the expected audit output
- [ ] Input `Hello\n\nThere` with `standard.txt` matches the expected audit output
- [ ] Input `123!` with `standard.txt` produces correct ASCII-art output
- [ ] Input `{Hello}` with `standard.txt` produces correct ASCII-art output

---

## 6. Architecture

## Architecture

The project follows a **Pipeline Architecture**.

This means the program processes data through a clear sequence of steps, where each step has one responsibility and passes its result to the next step.

```text
User Input
→ CLI Validation
→ Banner Selection
→ Banner Loading & Mapping
→ Input Normalization
→ ASCII Rendering
→ Output Printing
→ Repeat Loop
```

### Why Pipeline Architecture

Pipeline architecture fits this project because the program has a fixed and predictable flow. The input must be collected first, then the banner must be selected and loaded, then the string must be normalized, rendered, and printed. Each stage depends on the output of the previous stage.

This keeps the code simple, readable, and easy to test.

### Benefits

- Clear separation of responsibilities
- Easier unit testing for each step
- Easier debugging because problems can be isolated to one stage
- Cleaner `main.go`, since it only coordinates the pipeline
- Easier future extension, such as adding file export or more banner styles

### Tradeoffs

- More files and packages than a single-file solution
- Slightly more structure than the minimum required
- Requires clear communication between packages

### Architecture Sketch

```text
+-------------+
| User Input  |
+-------------+
       |
       v
+-------------+
|    CLI      |
+-------------+
       |
       v
+----------------+
| Banner Choice  |
+----------------+
       |
       v
+--------------------------+
| Banner Loading & Mapping |
+--------------------------+
       |
       v
+---------------------+
| Input Normalization |
+---------------------+
       |
       v
+-----------------+
| ASCII Renderer  |
+-----------------+
       |
       v
+----------------+
| Output Printer |
+----------------+
       |
       v
+-------------+
| Repeat Loop |
+-------------+
```

---


## 7. Milestones

1. Banner Parsing Works
2. Rendering Engine Works
3. Output Printing Works
4. Interactive CLI Works
5. Full Integration Completed
6. Testing & Cleanup Completed

---

## 8. Risks / Open Questions

### Risks

- Incorrect banner parsing leading to broken output
- Incorrect handling of `\n` sequences
- Unsupported characters causing errors or crashes
- Output misalignment due to incorrect row building
- Infinite loop or improper CLI exit handling
- Missing or invalid banner files
- Tight coupling between CLI, rendering, and banner logic

### Open Questions

- How should unsupported characters be handled? (Recommended: return error)
- Should banner files be loaded once or on every loop? (Recommended: load once per selection)
- Should error messages follow strict formatting?
- How should trailing newlines be handled?

## 9. Integration Contract

Agree on function signatures BEFORE coding:

Banner
LoadBanner(path string) (map[rune][]string, error)
Renderer
NormalizeInput(input string) []string

BuildASCII(lines []string, banner map[rune][]string) ([]string, error)
Output
PrintASCII(output []string)
CLI
Run() (input string, bannerPath string, exit bool)