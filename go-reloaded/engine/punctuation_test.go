package engine

import (
	"reflect"
	"testing"
)

func TestApplyPunctuationNormalization(t *testing.T) {
	tests := []struct {
		name     string
		input    []Token
		expected []Token
	}{
		{
			name: "basic punctuation attachment",
			input: []Token{
				{Type: TokenText, Value: "Hello"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenPunctuation, Value: ","},
				{Type: TokenSpace, Value: " "},
				{Type: TokenText, Value: "world"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenPunctuation, Value: "!"},
			},
			expected: []Token{
				{Type: TokenText, Value: "Hello"},
				{Type: TokenPunctuation, Value: ","},
				{Type: TokenSpace, Value: " "},
				{Type: TokenText, Value: "world"},
				{Type: TokenPunctuation, Value: "!"},
			},
		},
		{
			name: "punctuation groups preserved",
			input: []Token{
				{Type: TokenText, Value: "I"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenText, Value: "was"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenText, Value: "thinking"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenPunctuation, Value: "..."},
				{Type: TokenSpace, Value: " "},
				{Type: TokenText, Value: "You"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenText, Value: "were"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenText, Value: "right"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenPunctuation, Value: "!?"},
			},
			expected: []Token{
				{Type: TokenText, Value: "I"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenText, Value: "was"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenText, Value: "thinking"},
				{Type: TokenPunctuation, Value: "..."},
				{Type: TokenSpace, Value: " "},
				{Type: TokenText, Value: "You"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenText, Value: "were"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenText, Value: "right"},
				{Type: TokenPunctuation, Value: "!?"},
			},
		},
		{
			name: "punctuation with immediately following text",
			input: []Token{
				{Type: TokenText, Value: "Don"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenText, Value: "not"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenText, Value: "be"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenText, Value: "sad"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenPunctuation, Value: ","},
				{Type: TokenText, Value: "because"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenText, Value: "sad"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenText, Value: "backwards"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenText, Value: "is"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenText, Value: "das"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenPunctuation, Value: "."},
			},
			expected: []Token{
				{Type: TokenText, Value: "Don"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenText, Value: "not"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenText, Value: "be"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenText, Value: "sad"},
				{Type: TokenPunctuation, Value: ","},
				{Type: TokenSpace, Value: " "},
				{Type: TokenText, Value: "because"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenText, Value: "sad"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenText, Value: "backwards"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenText, Value: "is"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenText, Value: "das"},
				{Type: TokenPunctuation, Value: "."},
			},
		},
		{
			name: "punctuation at end of text",
			input: []Token{
				{Type: TokenText, Value: "Hey"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenPunctuation, Value: "!"},
			},
			expected: []Token{
				{Type: TokenText, Value: "Hey"},
				{Type: TokenPunctuation, Value: "!"},
			},
		},
		{
			name: "multiple punctuation groups",
			input: []Token{
				{Type: TokenText, Value: "Hey"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenPunctuation, Value: "!"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenPunctuation, Value: "!"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenPunctuation, Value: "!!"},
			},
			expected: []Token{
				{Type: TokenText, Value: "Hey"},
				{Type: TokenPunctuation, Value: "!"},
				{Type: TokenPunctuation, Value: "!"},
				{Type: TokenPunctuation, Value: "!!"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ApplyPunctuationNormalization(tt.input)
			if !reflect.DeepEqual(got, tt.expected) {
				t.Fatalf("%s failed\ninput: %#v\nexpected: %#v\ngot:      %#v", tt.name, tt.input, tt.expected, got)
			}
		})
	}
}
