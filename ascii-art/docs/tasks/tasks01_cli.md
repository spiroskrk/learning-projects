# Task 01 - CLI Analysis

## Sources Reviewed

- `docs/prd.md`
- `internal/cli/args.go`
- `internal/cli/mode_picker.go`
- `internal/cli/interactive.go`
- `internal/cli/cli_test.go`
- `internal/cli/interactive_test.go`

## Task Goal

The CLI package should collect valid user input, select a supported banner, and signal whether the program should exit. The PRD describes an interactive loop that keeps asking for input until `/exit`; the current code also adds argument mode for audit compatibility.

## Expected Behavior From PRD

- Start with a text input prompt.
- Exit cleanly when the user types `/exit` at any prompt.
- Reject empty string input and continue prompting.
- Prompt for one of three banners:
  - `1` -> `banners/standard.txt`
  - `2` -> `banners/shadow.txt`
  - `3` -> `banners/thinkertoy.txt`
- Reject invalid banner choices with a clear message.
- Continue after recoverable input errors.
- Support repeated interaction until the user exits.

## Current CLI Shape

The CLI package is currently split across three implementation files:

- `args.go`
  - `RunArgumentMode(args []string) (string, string, error)`
  - Supports text plus optional banner argument.
  - Defaults to `banners/standard.txt`.
  - Accepts banner names with or without `.txt`.

- `mode_picker.go`
  - `PickMode(args []string) (string, string, bool, error)`
  - Chooses interactive mode when `len(args) == 1`.
  - Chooses argument mode otherwise.

- `interactive.go`
  - `RunInteractive() (string, string, bool, error)`
  - Reads from `os.Stdin`.
  - Rejects empty text and re-prompts.
  - Allows `/exit` at text and banner prompts.
  - Returns selected text, banner path, exit flag, and error.

## Gaps Against PRD

- Invalid banner choices do not retry.
  - Current behavior returns `errors.New("invalid banner choice")`.
  - PRD and `internal/cli/test_cases.md` expect banner selection to retry, for example `hello` + `9` + `2`.

- Interactive mode only collects one request.
  - `RunInteractive` returns after one valid text and banner selection.
  - The PRD says the program repeats after printing output until `/exit`.
  - This can be handled either by `main.go` or by changing the CLI contract, but the responsibility must be explicit.

- Error messages are inconsistent with the PRD.
  - Current empty input message: `Empty string is not valid`.
  - PRD acceptance text: `No valid string input`.
  - Current invalid banner error: `invalid banner choice`.
  - PRD acceptance text: `Invalid banner choice`.

- `RunArgumentMode` assumes at least two args.
  - `RunArgumentMode([]string{"cmd"})` or an empty slice can panic because it reads `args[1]`.
  - `PickMode` avoids this for normal `os.Args`, but unit tests or direct package callers can still expose it.

- Banner argument strictness is unclear.
  - The PRD says only `standard.txt`, `shadow.txt`, and `thinkertoy.txt` are supported.
  - Current argument mode also accepts `standard`, `shadow`, and `thinkertoy`.
  - This may be useful audit compatibility, but it should be documented as intentional.

- CLI tests are missing.
  - `internal/cli/cli_test.go` is empty.
  - `internal/cli/interactive_test.go` is empty.

## Recommended Task Work

1. Decide the loop boundary.
   - Recommended: keep `RunInteractive` focused on collecting one valid request and let `main.go` own the full render-and-repeat loop.
   - Document this clearly because the PRD currently assigns repeat behavior to the CLI task.

2. Make invalid banner input recoverable.
   - Print or return a clear invalid-choice message.
   - Continue prompting for banner selection until the user enters `1`, `2`, `3`, or `/exit`.

3. Harden argument mode validation.
   - Return an error when fewer than two args are passed to `RunArgumentMode`.
   - Keep the existing `len(args) > 3` validation.

4. Align user-facing messages.
   - Choose one exact wording for empty input and invalid banner choice.
   - Update code and tests to match the chosen wording.

5. Add CLI unit tests.
   - Argument mode:
     - text only defaults to standard banner.
     - text plus valid banner returns the matching banner path.
     - empty text returns an error.
     - too many args returns an error.
     - invalid banner returns an error.
     - too few args returns an error instead of panicking.
   - Mode picker:
     - `len(args) == 1` enters interactive mode.
     - `len(args) > 1` enters argument mode.
   - Interactive mode:
     - empty text retries.
     - `/exit` at text prompt returns `exit=true`.
     - `/exit` at banner prompt returns `exit=true`.
     - valid banner numbers map to the correct paths.
     - invalid banner choice retries instead of failing.

## Testing Concern

`RunInteractive` currently reads directly from `os.Stdin` and prints directly to stdout. That makes tests awkward. A small internal helper that accepts an `io.Reader` and output writers would allow deterministic tests without changing the public CLI behavior.

Example shape:

```go
func runInteractive(in io.Reader, out io.Writer) (string, string, bool, error)
```

Then `RunInteractive` can call it with `os.Stdin` and `os.Stdout`.

## Acceptance Checklist

- [ ] Empty text input is rejected and the text prompt repeats.
- [ ] `/exit` exits from the text prompt.
- [ ] `/exit` exits from the banner prompt.
- [ ] Banner choices `1`, `2`, and `3` return the correct banner paths.
- [ ] Invalid banner choices are recoverable and prompt again.
- [ ] Argument mode handles valid text and optional supported banner.
- [ ] Argument mode rejects empty text, missing text, invalid banner, and too many args.
- [ ] CLI behavior is covered by unit tests.
- [ ] The repeat loop ownership between `internal/cli` and `main.go` is documented and implemented consistently.
