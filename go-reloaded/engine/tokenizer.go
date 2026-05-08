package engine

import (
	"strings"
	"unicode"
)

// TokenType represents the type of a token
type TokenType int

const (
	TokenText        TokenType = iota // Alphanumeric sequences (words, numbers), including valid apostrophes
	TokenCommand                      // Valid command patterns like (up), (hex), (up, 2)
	TokenPunctuation                  // Groups of punctuation marks (., ,, !, ?, :, ;)
	TokenQuote                        // Single quote delimiters
	TokenSpace                        // Whitespace sequences
)

// Token represents a lexical token
type Token struct {
	Type  TokenType
	Value string
}

// isAlphanumeric checks if a rune is a letter or digit
func isAlphanumeric(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r)
}

// isPunctuation checks if a rune is a punctuation mark
func isPunctuation(r rune) bool {
	return strings.ContainsRune(".,!?;:", r)
}

// isValidCommand checks if a string is a valid command (including parentheses)
func isValidCommand(s string) bool {
	if len(s) < 3 || s[0] != '(' || s[len(s)-1] != ')' {
		return false
	}
	content := s[1 : len(s)-1]
	parts := strings.Split(content, ",")
	if len(parts) > 2 {
		return false
	}
	cmd := strings.TrimSpace(parts[0])
	if cmd != "up" && cmd != "low" && cmd != "cap" && cmd != "hex" && cmd != "bin" {
		return false
	}
	if len(parts) == 1 {
		return true
	}
	// len == 2
	numStr := strings.TrimSpace(parts[1])
	for _, r := range numStr {
		if !unicode.IsDigit(r) {
			return false
		}
	}
	return true
}

// isValidCommandFrom checks if there's a valid command starting at pos
func isValidCommandFrom(input string, pos int) bool {
	closeIdx := strings.Index(input[pos:], ")")
	if closeIdx == -1 {
		return false
	}
	end := pos + closeIdx + 1
	candidate := input[pos:end]
	return isValidCommand(candidate)
}

// Tokenize converts input string into a slice of tokens
func Tokenize(input string) []Token {
	var tokens []Token
	pos := 0
	for pos < len(input) {
		char := rune(input[pos])
		if unicode.IsSpace(char) {
			// Consume space
			start := pos
			for pos < len(input) && unicode.IsSpace(rune(input[pos])) {
				pos++
			}
			tokens = append(tokens, Token{TokenSpace, input[start:pos]})
		} else if isPunctuation(char) {
			// Consume punctuation group
			start := pos
			for pos < len(input) && isPunctuation(rune(input[pos])) {
				pos++
			}
			tokens = append(tokens, Token{TokenPunctuation, input[start:pos]})
		} else if char == '\'' {
			// Quote token
			tokens = append(tokens, Token{TokenQuote, "'"})
			pos++
		} else if char == '(' && isValidCommandFrom(input, pos) {
			// Valid command
			closeIdx := strings.Index(input[pos:], ")")
			end := pos + closeIdx + 1
			candidate := input[pos:end]
			tokens = append(tokens, Token{TokenCommand, candidate})
			pos = end
		} else {
			// Text token
			start := pos
			for pos < len(input) {
				c := rune(input[pos])
				if c == '(' && isValidCommandFrom(input, pos) {
					break
				}
				if unicode.IsSpace(c) || isPunctuation(c) {
					// Check if we're inside unclosed parentheses
					openCount := 0
					for i := start; i < pos; i++ {
						if input[i] == '(' {
							openCount++
						} else if input[i] == ')' {
							openCount--
						}
					}
					if openCount > 0 {
						// Inside parentheses, treat space/punctuation as regular character
						pos++
						continue
					}
					break
				}
				if c == '\'' {
					// Check if valid apostrophe: prev is alnum and next is alnum
					if pos > start && isAlphanumeric(rune(input[pos-1])) && pos+1 < len(input) && isAlphanumeric(rune(input[pos+1])) {
						// Include it
						pos++
						continue
					} else {
						// Stop before invalid apostrophe
						break
					}
				}
				pos++
			}
			if pos > start {
				tokens = append(tokens, Token{TokenText, input[start:pos]})
			} else {
				// If no progress, skip invalid char (shouldn't happen)
				pos++
			}
		}
	}
	return tokens
}
