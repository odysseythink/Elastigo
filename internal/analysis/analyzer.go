package analysis

import (
	"strings"
	"unicode"
)

// Token represents a single analyzed token.
type Token struct {
	Token       string `json:"token"`
	StartOffset int    `json:"start_offset"`
	EndOffset   int    `json:"end_offset"`
	Type        string `json:"type"`
	Position    int    `json:"position"`
}

// Analyze tokenizes text using the named analyzer.
// Supported analyzers: "standard", "whitespace", "simple", "keyword".
func Analyze(text, analyzer string) []Token {
	switch analyzer {
	case "whitespace":
		return analyzeWhitespace(text)
	case "simple":
		return analyzeSimple(text)
	case "keyword":
		return analyzeKeyword(text)
	default:
		// "standard" is the default
		return analyzeStandard(text)
	}
}

// analyzeStandard splits on non-alphanumeric characters and lowercases tokens.
func analyzeStandard(text string) []Token {
	var tokens []Token
	pos := 0
	start := -1
	for i, ch := range text {
		if unicode.IsLetter(ch) || unicode.IsDigit(ch) {
			if start == -1 {
				start = i
			}
		} else {
			if start != -1 {
				tok := strings.ToLower(text[start:i])
				tokens = append(tokens, Token{
					Token:       tok,
					StartOffset: start,
					EndOffset:   i,
					Type:        "<ALPHANUM>",
					Position:    pos,
				})
				pos++
				start = -1
			}
		}
	}
	if start != -1 {
		tok := strings.ToLower(text[start:])
		tokens = append(tokens, Token{
			Token:       tok,
			StartOffset: start,
			EndOffset:   len(text),
			Type:        "<ALPHANUM>",
			Position:    pos,
		})
	}
	return tokens
}

// analyzeWhitespace splits on whitespace, preserving case.
func analyzeWhitespace(text string) []Token {
	var tokens []Token
	parts := strings.Fields(text)
	pos := 0
	offset := 0
	for _, part := range parts {
		idx := strings.Index(text[offset:], part)
		start := offset + idx
		end := start + len(part)
		tokens = append(tokens, Token{
			Token:       part,
			StartOffset: start,
			EndOffset:   end,
			Type:        "word",
			Position:    pos,
		})
		pos++
		offset = end
	}
	return tokens
}

// analyzeSimple splits on non-letter characters and lowercases tokens.
func analyzeSimple(text string) []Token {
	var tokens []Token
	pos := 0
	start := -1
	for i, ch := range text {
		if unicode.IsLetter(ch) {
			if start == -1 {
				start = i
			}
		} else {
			if start != -1 {
				tok := strings.ToLower(text[start:i])
				tokens = append(tokens, Token{
					Token:       tok,
					StartOffset: start,
					EndOffset:   i,
					Type:        "word",
					Position:    pos,
				})
				pos++
				start = -1
			}
		}
	}
	if start != -1 {
		tok := strings.ToLower(text[start:])
		tokens = append(tokens, Token{
			Token:       tok,
			StartOffset: start,
			EndOffset:   len(text),
			Type:        "word",
			Position:    pos,
		})
	}
	return tokens
}

// analyzeKeyword returns the whole text as a single token.
func analyzeKeyword(text string) []Token {
	if text == "" {
		return []Token{}
	}
	return []Token{
		{
			Token:       text,
			StartOffset: 0,
			EndOffset:   len(text),
			Type:        "word",
			Position:    0,
		},
	}
}
