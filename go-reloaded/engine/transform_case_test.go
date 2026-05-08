package engine

import (
	"reflect"
	"testing"
)

func TestApplyCaseTransformations(t *testing.T) {
	tests := []struct {
		name     string
		input    []Token
		expected []Token
	}{
		{
			name: "up transforms previous text token",
			input: []Token{
				{Type: TokenText, Value: "go"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenCommand, Value: "(up)"},
			},
			expected: []Token{
				{Type: TokenText, Value: "GO"},
			},
		},
		{
			name: "low transforms previous text token",
			input: []Token{
				{Type: TokenText, Value: "SHOUTING"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenCommand, Value: "(low)"},
			},
			expected: []Token{
				{Type: TokenText, Value: "shouting"},
			},
		},
		{
			name: "cap transforms previous text token",
			input: []Token{
				{Type: TokenText, Value: "bridge"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenCommand, Value: "(cap)"},
			},
			expected: []Token{
				{Type: TokenText, Value: "Bridge"},
			},
		},
		{
			name: "up N transforms previous N text tokens",
			input: []Token{
				{Type: TokenText, Value: "we"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenText, Value: "are"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenText, Value: "here"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenCommand, Value: "(up, 2)"},
			},
			expected: []Token{
				{Type: TokenText, Value: "we"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenText, Value: "ARE"},
				{Type: TokenSpace, Value: " "},
				{Type: TokenText, Value: "HERE"},
			},
		},
		{
			name: "command ignored when no previous text token exists",
			input: []Token{
				{Type: TokenCommand, Value: "(up)"},
			},
			expected: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ApplyCaseTransformations(tt.input)
			if !reflect.DeepEqual(got, tt.expected) {
				t.Fatalf("%s failed\ninput: %#v\nexpected: %#v\ngot:      %#v", tt.name, tt.input, tt.expected, got)
			}
		})
	}
}
