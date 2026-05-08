package engine

import (
	"reflect"
	"testing"
)

func TestApplyQuoteProcessing(t *testing.T) {
	tests := []struct {
		name     string
		input    []Token
		expected []Token
	}{
		{
			name: "remove spaces inside paired quotes",
			input: []Token{
				{Type: TokenQuote, Value: "'"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenText, Value: "hello"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenQuote, Value: "'"},
			},
			expected: []Token{
				{Type: TokenQuote, Value: "'"},
				{Type: TokenText, Value: "hello"},
				{Type: TokenQuote, Value: "'"},
			},
		},
		{
			name: "remove spaces inside paired quotes with multiple words",
			input: []Token{
				{Type: TokenQuote, Value: "'"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenText, Value: "how"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenText, Value: "are"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenText, Value: "you"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenQuote, Value: "'"},
			},
			expected: []Token{
				{Type: TokenQuote, Value: "'"},
				{Type: TokenText, Value: "how"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenText, Value: "are"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenText, Value: "you"},
				{Type: TokenQuote, Value: "'"},
			},
		},
		{
			name: "apostrophe inside word is untouched",
			input: []Token{
				{Type: TokenText, Value: "don't"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenText, Value: "stop"},
			},
			expected: []Token{
				{Type: TokenText, Value: "don't"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenText, Value: "stop"},
			},
		},
		{
			name: "spaces removed inside quoted phrase in sentence",
			input: []Token{
				{Type: TokenText, Value: "He"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenText, Value: "said"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenQuote, Value: "'"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenText, Value: "don't"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenText, Value: "panic"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenQuote, Value: "'"},
			},
			expected: []Token{
				{Type: TokenText, Value: "He"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenText, Value: "said"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenQuote, Value: "'"},
				{Type: TokenText, Value: "don't"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenText, Value: "panic"},
				{Type: TokenQuote, Value: "'"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ApplyQuoteProcessing(tt.input)
			if !reflect.DeepEqual(got, tt.expected) {
				t.Fatalf("%s\ninput: %#v\nexpected: %#v\ngot:      %#v", tt.name, tt.input, tt.expected, got)
			}
		})
	}
}

func TestApplyArticleProcessing(t *testing.T) {
	tests := []struct {
		name     string
		input    []Token
		expected []Token
	}{
		{
			name: "a before apple becomes an",
			input: []Token{
				{Type: TokenText, Value: "a"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenText, Value: "apple"},
			},
			expected: []Token{
				{Type: TokenText, Value: "an"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenText, Value: "apple"},
			},
		},
		{
			name: "A before apple becomes An",
			input: []Token{
				{Type: TokenText, Value: "A"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenText, Value: "apple"},
			},
			expected: []Token{
				{Type: TokenText, Value: "An"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenText, Value: "apple"},
			},
		},
		{
			name: "a before honest becomes an",
			input: []Token{
				{Type: TokenText, Value: "a"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenText, Value: "honest"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenText, Value: "man"},
			},
			expected: []Token{
				{Type: TokenText, Value: "an"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenText, Value: "honest"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenText, Value: "man"},
			},
		},
		{
			name: "A before honest becomes An",
			input: []Token{
				{Type: TokenText, Value: "A"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenText, Value: "honest"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenText, Value: "man"},
			},
			expected: []Token{
				{Type: TokenText, Value: "An"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenText, Value: "honest"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenText, Value: "man"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ApplyArticleProcessing(tt.input)
			if !reflect.DeepEqual(got, tt.expected) {
				t.Fatalf("%s\ninput: %#v\nexpected: %#v\ngot:      %#v", tt.name, tt.input, tt.expected, got)
			}
		})
	}
}
