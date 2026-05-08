package engine

import "testing"

func TestAuditCase1(t *testing.T) {
	input := "If I make you BREAKFAST IN BED (low, 3) just say thank you instead of: how (cap) did you get in my house (up, 2) ?"
	expected := "If I make you breakfast in bed just say thank you instead of: How did you get in MY HOUSE?"
	got := Process(input)
	if got != expected {
		t.Fatalf("Audit Case 1 failed\ninput: %q\nexpected: %q\ngot: %q", input, expected, got)
	}
}

func TestAuditCase2(t *testing.T) {
	input := "I have to pack 101 (bin) outfits. Packed 1a (hex) just to be sure"
	expected := "I have to pack 5 outfits. Packed 26 just to be sure"
	got := Process(input)
	if got != expected {
		t.Fatalf("Audit Case 2 failed\ninput: %q\nexpected: %q\ngot: %q", input, expected, got)
	}
}

func TestAuditCase3(t *testing.T) {
	input := "Don not be sad ,because sad backwards is das . And das not good"
	expected := "Don not be sad, because sad backwards is das. And das not good"
	got := Process(input)
	if got != expected {
		t.Fatalf("Audit Case 3 failed\ninput: %q\nexpected: %q\ngot: %q", input, expected, got)
	}
}

func TestAuditCase4(t *testing.T) {
	input := "harold wilson (cap, 2) : ' I am a optimist ,but a optimist who carries a raincoat . '"
	expected := "Harold Wilson: 'I am an optimist, but an optimist who carries a raincoat.'"
	got := Process(input)
	if got != expected {
		t.Fatalf("Audit Case 4 failed\ninput: %q\nexpected: %q\ngot: %q", input, expected, got)
	}
}

func TestExtraPunctuationGroups(t *testing.T) {
	input := "I was thinking ... You were right !?"
	expected := "I was thinking... You were right!?"
	got := Process(input)
	if got != expected {
		t.Fatalf("Extra Test 1 failed\ninput: %q\nexpected: %q\ngot: %q", input, expected, got)
	}
}

func TestExtraQuoteSpacingWithPunctuation(t *testing.T) {
	input := "She said : ' hello world '"
	expected := "She said: 'hello world'"
	got := Process(input)
	if got != expected {
		t.Fatalf("Extra Test 2 failed\ninput: %q\nexpected: %q\ngot: %q", input, expected, got)
	}
}

func TestExtraArticleConversion(t *testing.T) {
	input := "It was a amazing day and a honest mistake"
	expected := "It was an amazing day and an honest mistake"
	got := Process(input)
	if got != expected {
		t.Fatalf("Extra Test 3 failed\ninput: %q\nexpected: %q\ngot: %q", input, expected, got)
	}
}

func TestExtraPreviousNWordsTransformation(t *testing.T) {
	input := "we are learning go now (up, 3)"
	expected := "we are LEARNING GO NOW"
	got := Process(input)
	if got != expected {
		t.Fatalf("Extra Test 4 failed\ninput: %q\nexpected: %q\ngot: %q", input, expected, got)
	}
}
