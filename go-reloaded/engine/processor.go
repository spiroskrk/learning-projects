package engine

import (
	"strconv"
	"strings"
	"unicode"
)

// Process applies transformations to the input text
func Process(input string) string {
	tokens := Tokenize(input)
	tokens = ApplyInvalidCommandHandling(tokens)
	tokens = ApplyNumberConversions(tokens)
	tokens = ApplyCaseTransformations(tokens)
	tokens = ApplyPunctuationNormalization(tokens)
	tokens = ApplyQuoteProcessing(tokens)
	tokens = ApplyArticleProcessing(tokens)
	tokens = ApplySpaceNormalization(tokens)
	return RenderTokens(tokens)
}

// ApplySpaceNormalization merges multiple consecutive spaces into a single space
func ApplySpaceNormalization(tokens []Token) []Token {
	var result []Token
	for _, token := range tokens {
		if token.Type == TokenSpace {
			if len(result) > 0 && result[len(result)-1].Type == TokenSpace {
				// already have a space, skip this one
				continue
			} else {
				result = append(result, Token{TokenSpace, " "})
			}
		} else {
			result = append(result, token)
		}
	}
	return result
}

// ApplyPunctuationNormalization normalizes spacing around punctuation tokens
func ApplyPunctuationNormalization(tokens []Token) []Token {
	var result []Token
	i := 0
	for i < len(tokens) {
		token := tokens[i]
		if token.Type == TokenPunctuation {
			// Remove all spaces before this punctuation
			for len(result) > 0 && result[len(result)-1].Type == TokenSpace {
				result = result[:len(result)-1]
			}
			// Add the punctuation
			result = append(result, token)
			// Skip any spaces immediately after
			i++
			for i < len(tokens) && tokens[i].Type == TokenSpace {
				i++
			}
			// Add exactly one space after, unless it's the last token or next is punctuation
			// Only add space if there's a previous word (len(result) > 1)
			if i < len(tokens) && tokens[i].Type != TokenPunctuation && len(result) > 1 {
				result = append(result, Token{TokenSpace, " "})
			}
			// Note: i is already incremented
		} else {
			result = append(result, token)
			i++
		}
	}
	return result
}

// ApplyQuoteProcessing removes spaces immediately inside quote pairs
func ApplyQuoteProcessing(tokens []Token) []Token {
	var result []Token
	inside := false
	i := 0
	for i < len(tokens) {
		token := tokens[i]
		if token.Type == TokenQuote {
			if inside {
				// Closing quote, remove any trailing space
				if len(result) > 0 && result[len(result)-1].Type == TokenSpace {
					result = result[:len(result)-1]
				}
			}
			result = append(result, token)
			inside = !inside
			i++
			if inside {
				// Opening quote, skip any leading spaces
				for i < len(tokens) && tokens[i].Type == TokenSpace {
					i++
				}
			}
		} else {
			result = append(result, token)
			i++
		}
	}
	return result
}

// ApplyArticleProcessing adjusts articles 'a' and 'an' based on the following word
func ApplyArticleProcessing(tokens []Token) []Token {
	var result []Token
	for i, token := range tokens {
		if token.Type == TokenText && (strings.ToLower(token.Value) == "a" || strings.ToLower(token.Value) == "an") {
			// Find the next text token
			nextText := ""
			for j := i + 1; j < len(tokens); j++ {
				if tokens[j].Type == TokenText {
					nextText = tokens[j].Value
					break
				}
			}
			if nextText != "" {
				first := strings.ToLower(nextText[0:1])
				isVowel := first == "a" || first == "e" || first == "i" || first == "o" || first == "u" || first == "h"
				if strings.ToLower(token.Value) == "a" && isVowel {
					if token.Value == "A" {
						result = append(result, Token{TokenText, "An"})
					} else {
						result = append(result, Token{TokenText, "an"})
					}
				} else if strings.ToLower(token.Value) == "an" && !isVowel {
					if token.Value == "An" {
						result = append(result, Token{TokenText, "A"})
					} else {
						result = append(result, Token{TokenText, "a"})
					}
				} else {
					result = append(result, token)
				}
			} else {
				result = append(result, token)
			}
		} else {
			result = append(result, token)
		}
	}
	return result
}

// ApplyNumberConversions applies number conversion commands to tokens
func ApplyNumberConversions(tokens []Token) []Token {
	var result []Token
	for _, token := range tokens {
		if token.Type == TokenCommand && isNumberCommand(token.Value) {
			success := applyNumberConversion(&result, token.Value)
			if !success {
				result = append(result, Token{TokenText, "(Invalid conversion)"})
			}
			continue
		}
		result = append(result, token)
	}
	return result
}

// ApplyCaseTransformations applies case transformation commands to tokens
func ApplyCaseTransformations(tokens []Token) []Token {
	var result []Token
	for _, token := range tokens {
		if token.Type == TokenCommand && isCaseCommand(token.Value) {
			// Apply the transformation (validation already done in ApplyInvalidCommandHandling)
			cmdType, n := parseCaseCommand(token.Value)
			applyTransformation(result, cmdType, n)
			// Do not add the command token to result
			// Also remove the immediately preceding space if it exists
			if len(result) > 0 && result[len(result)-1].Type == TokenSpace {
				result = result[:len(result)-1]
			}
		} else {
			result = append(result, token)
		}
	}
	return result
}

// isCaseCommand checks if the command is a case transformation
func isCaseCommand(cmd string) bool {
	content := cmd[1 : len(cmd)-1] // remove ()
	return strings.HasPrefix(content, "up") || strings.HasPrefix(content, "low") || strings.HasPrefix(content, "cap")
}

// isInvalidCommandPattern checks if a text token looks like an invalid command
func isInvalidCommandPattern(value string) bool {
	// Must start and end with parentheses
	if len(value) < 3 || value[0] != '(' || value[len(value)-1] != ')' {
		return false
	}
	// Extract content between parentheses
	content := value[1 : len(value)-1]
	parts := strings.Split(content, ",")
	if len(parts) > 2 {
		return true // too many parts
	}
	// Check keyword
	cmd := strings.TrimSpace(parts[0])
	// Valid keywords
	if cmd == "up" || cmd == "low" || cmd == "cap" || cmd == "hex" || cmd == "bin" {
		// But if there's an N parameter, it must be valid
		if len(parts) == 2 {
			numStr := strings.TrimSpace(parts[1])
			if n, err := strconv.Atoi(numStr); err != nil || n <= 0 {
				return true // invalid N
			}
		}
		return false // valid command
	}
	// Unknown keyword - looks like a command but invalid
	return true
}

// ApplyInvalidCommandHandling replaces invalid command patterns with error message
func ApplyInvalidCommandHandling(tokens []Token) []Token {
	var result []Token
	for _, token := range tokens {
		if token.Type == TokenText && isInvalidCommandPattern(token.Value) {
			result = append(result, Token{TokenText, "(This command is invalid.)"})
		} else if token.Type == TokenCommand && isCommandWithInvalidN(token.Value) {
			// Check if it's a case command with invalid N
			if isCaseCommand(token.Value) {
				result = append(result, Token{TokenText, "(This command is invalid. N should be a positive number.)"})
			} else {
				result = append(result, Token{TokenText, "(This command is invalid.)"})
			}
		} else {
			result = append(result, token)
		}
	}
	return result
}

// isCommandWithInvalidN checks if a TokenCommand has an invalid N parameter (N <= 0)
func isCommandWithInvalidN(value string) bool {
	if len(value) < 3 || value[0] != '(' || value[len(value)-1] != ')' {
		return false
	}
	content := value[1 : len(value)-1]
	parts := strings.Split(content, ",")
	if len(parts) != 2 {
		return false // no N parameter
	}
	numStr := strings.TrimSpace(parts[1])
	if n, err := strconv.Atoi(numStr); err != nil || n <= 0 {
		return true // invalid N
	}
	return false
}

// parseCaseCommand parses the command to get type and N
func parseCaseCommand(cmd string) (string, int) {
	content := cmd[1 : len(cmd)-1]
	parts := strings.Split(content, ",")
	cmdType := strings.TrimSpace(parts[0])
	n := 1
	if len(parts) > 1 {
		nStr := strings.TrimSpace(parts[1])
		if val, err := strconv.Atoi(nStr); err == nil && val > 0 {
			n = val
		}
	}
	return cmdType, n
}

// isNumberCommand checks if the command is a number conversion
func isNumberCommand(cmd string) bool {
	content := cmd[1 : len(cmd)-1]
	return content == "hex" || content == "bin"
}

// applyNumberConversion applies a numeric conversion to the previous text token
// Returns false only if a conversion was attempted but failed (invalid number)
// Returns true if conversion succeeded or if there was no text token to convert
func applyNumberConversion(result *[]Token, cmd string) bool {
	for j := len(*result) - 1; j >= 0; j-- {
		if (*result)[j].Type == TokenText {
			newValue, success := convertNumber((*result)[j].Value, cmd)
			(*result)[j].Value = newValue
			return success
		}
	}
	return true // no previous text token found - not an error
}

// convertNumber converts a numeric word from hex or bin to decimal
// Returns (converted_value, success_flag)
func convertNumber(word, cmd string) (string, bool) {
	base := 10
	if cmd == "(hex)" {
		base = 16
	} else if cmd == "(bin)" {
		base = 2
	}
	value, err := strconv.ParseInt(word, base, 64)
	if err != nil {
		return word, false
	}
	return strconv.FormatInt(value, 10), true
}

// applyTransformation applies the transformation to the last n text tokens in result
func applyTransformation(result []Token, cmdType string, n int) {
	// Find the last n text tokens
	var textIndices []int
	for j := len(result) - 1; j >= 0 && len(textIndices) < n; j-- {
		if result[j].Type == TokenText {
			textIndices = append(textIndices, j)
		}
	}
	// Apply transformation
	for _, idx := range textIndices {
		result[idx].Value = transformWord(result[idx].Value, cmdType)
	}
}

// transformWord applies the case transformation to a word
func transformWord(word, cmdType string) string {
	switch cmdType {
	case "up":
		return strings.ToUpper(word)
	case "low":
		return strings.ToLower(word)
	case "cap":
		if len(word) == 0 {
			return word
		}
		return string(unicode.ToUpper(rune(word[0]))) + strings.ToLower(word[1:])
	default:
		return word
	}
}

// RenderTokens converts tokens back to string
func RenderTokens(tokens []Token) string {
	var sb strings.Builder
	for _, token := range tokens {
		sb.WriteString(token.Value)
	}
	return sb.String()
}