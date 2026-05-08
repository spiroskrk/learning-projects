package engine

import (
	"reflect"
	"testing"
)

func TestTokenize(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []Token
	}{
		{
			name:  "apostrophe inside word",
			input: "don't stop",
			expected: []Token{
				{Type: TokenText, Value: "don't"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenText, Value: "stop"},
			},
		},
		{
			name:  "quotes as delimiters",
			input: "' hello '",
			expected: []Token{
				{Type: TokenQuote, Value: "'"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenText, Value: "hello"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenQuote, Value: "'"},
			},
		},
		{
			name:  "punctuation groups",
			input: "wait ... what !?",
			expected: []Token{
				{Type: TokenText, Value: "wait"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenPunctuation, Value: "..."},
				{Type: TokenSpace, Value: " "},
				{Type: TokenText, Value: "what"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenPunctuation, Value: "!?"},
			},
		},
		{
			name:  "command detection",
			input: "go (up)",
			expected: []Token{
				{Type: TokenText, Value: "go"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenCommand, Value: "(up)"},
			},
		},
		{
			name:  "compound apostrophe and punctuation",
			input: "I'm here ,and you're late !",
			expected: []Token{
				{Type: TokenText, Value: "I'm"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenText, Value: "here"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenPunctuation, Value: ","},
				{Type: TokenText, Value: "and"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenText, Value: "you're"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenText, Value: "late"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenPunctuation, Value: "!"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Tokenize(tt.input)
			if !reflect.DeepEqual(got, tt.expected) {
				t.Fatalf("%s: tokens mismatch\ninput: %q\nexpected: %#v\ngot:      %#v", tt.name, tt.input, tt.expected, got)
			}
		})
	}
}
