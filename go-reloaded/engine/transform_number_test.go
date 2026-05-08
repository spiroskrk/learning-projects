package engine

import (
	"reflect"
	"testing"
)

func TestApplyNumberConversions(t *testing.T) {
	tests := []struct {
		name     string
		input    []Token
		expected []Token
	}{
		{
			name: "basic hex conversion",
			input: []Token{
				{Type: TokenText, Value: "1E"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenCommand, Value: "(hex)"},
			},
			expected: []Token{
				{Type: TokenText, Value: "30"},
				{Type: TokenSpace, Value: " "},
			},
		},
		{
			name: "basic binary conversion",
			input: []Token{
				{Type: TokenText, Value: "10"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenCommand, Value: "(bin)"},
			},
			expected: []Token{
				{Type: TokenText, Value: "2"},
				{Type: TokenSpace, Value: " "},
			},
		},
		{
			name: "sentence conversion",
			input: []Token{
				{Type: TokenText, Value: "I"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenText, Value: "have"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenText, Value: "101"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenCommand, Value: "(bin)"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenText, Value: "outfits"},
			},
			expected: []Token{
				{Type: TokenText, Value: "I"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenText, Value: "have"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenText, Value: "5"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenSpace, Value: " "},
				{Type: TokenText, Value: "outfits"},
			},
		},
		{
			name: "lowercase hex conversion",
			input: []Token{
				{Type: TokenText, Value: "1a"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenCommand, Value: "(hex)"},
			},
			expected: []Token{
				{Type: TokenText, Value: "26"},
				{Type: TokenSpace, Value: " "},
			},
		},
		{
			name: "no previous token",
			input: []Token{
				{Type: TokenCommand, Value: "(hex)"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenText, Value: "hello"},
			},
			expected: []Token{
				{Type: TokenSpace, Value: " "},
				{Type: TokenText, Value: "hello"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ApplyNumberConversions(tt.input)
			if !reflect.DeepEqual(got, tt.expected) {
				t.Fatalf("%s failed\ninput: %#v\nexpected: %#v\ngot:      %#v", tt.name, tt.input, tt.expected, got)
			}
		})
	}
}
