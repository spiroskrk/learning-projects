# Golden Tests — go-reloaded

## Official Audit Cases

### Audit Case 1
**Input:**
If I make you BREAKFAST IN BED (low, 3) just say thank you instead of: how (cap) did you get in my house (up, 2) ?

**Output:**
If I make you breakfast in bed just say thank you instead of: How did you get in MY HOUSE?

---

### Audit Case 2
**Input:**
I have to pack 101 (bin) outfits. Packed 1a (hex) just to be sure

**Output:**
I have to pack 5 outfits. Packed 26 just to be sure

---

### Audit Case 3
**Input:**
Don not be sad ,because sad backwards is das . And das not good

**Output:**
Don not be sad, because sad backwards is das. And das not good

---

### Audit Case 4
**Input:**
harold wilson (cap, 2) : ' I am a optimist ,but a optimist who carries a raincoat . '

**Output:**
Harold Wilson: 'I am an optimist, but an optimist who carries a raincoat.'

---

## Extra Golden Tests

### Extra Test 1 — punctuation groups
**Input:**
I was thinking ... You were right !?

**Output:**
I was thinking... You were right!?

---

### Extra Test 2 — quote spacing with punctuation
**Input:**
She said : ' hello world '

**Output:**
She said: 'hello world'

---

### Extra Test 3 — article conversion
**Input:**
It was a amazing day and a honest mistake

**Output:**
It was an amazing day and an honest mistake

---

### Extra Test 4 — previous N words transformation
**Input:**
we are learning go now (up, 3)

**Output:**
we are LEARNING GO NOW

---

## Focused Developer Tests

### Test A — single-word uppercase
**Input:**
go (up)

**Output:**
GO

---

### Test B — single-word lowercase
**Input:**
SHOUTING (low)

**Output:**
shouting

---

### Test C — basic punctuation attachment
**Input:**
Hello , world !

**Output:**
Hello, world!

---

### Test D — apostrophes inside words
**Input:**
I'm here ,and you're late !

**Output:**
I'm here, and you're late!