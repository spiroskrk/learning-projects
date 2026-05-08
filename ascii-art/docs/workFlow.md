## Team Workflow — 3-Person Split

### Workflow Order (Critical)

Do NOT work in parallel from the start.

### Phase 1 — Core Logic First

1. Person 2 → Banner mapping  
2. Person 3 → Renderer (use mock banner if needed)

### Phase 2 — Output

3. Person 3 → Printing

### Phase 3 — CLI

4. Person 1 → Interactive loop

### Phase 4 — Integration

5. Connect everything in `main.go`

---

## Integration Contract (Very Important)

Agree on function signatures BEFORE coding.

### Banner

```go
LoadBanner(path string) (map[rune][]string, error)
```

### Renderer

```go
NormalizeInput(input string) []string

BuildASCII(lines []string, banner map[rune][]string) ([]string, error)
```

### Output

```go
PrintASCII(output []string)
```

### CLI

```go
Run() (input string, bannerPath string, exit bool)
```

---

## Collaboration Rules

- No one modifies another person's package without agreement  
- Agree on interfaces before implementation  
- Each module must be testable independently  
- Merge only stable and tested code  

---

## Risk in Team Setup

**Main risk:**  
Person 2 (Banner) becomes a bottleneck.

**Mitigation:**  
Person 3 can use a temporary mock:

```go
banner['A'] = []string{"A","A","A","A","A","A","A","A"}
```

This allows parallel progress without blocking.

---

## Key Principle

```text
Build core logic first → then connect → then polish
```