package analysis

import (
	"regexp"
	"strings"
)

// Tokenizer splits input text into a slice of Tokens.
type Tokenizer interface {
	Tokenize(input string) []Token
}

// StandardTokenizer wraps the built-in standard analyzer logic.
type StandardTokenizer struct{}

func (t StandardTokenizer) Tokenize(input string) []Token {
	return analyzeStandard(input)
}

// WhitespaceTokenizer splits on whitespace, preserving case.
type WhitespaceTokenizer struct{}

func (t WhitespaceTokenizer) Tokenize(input string) []Token {
	return analyzeWhitespace(input)
}

// SimpleTokenizer splits on non-letter characters and lowercases.
type SimpleTokenizer struct{}

func (t SimpleTokenizer) Tokenize(input string) []Token {
	return analyzeSimple(input)
}

// KeywordTokenizer treats entire input as a single token.
type KeywordTokenizer struct{}

func (t KeywordTokenizer) Tokenize(input string) []Token {
	return analyzeKeyword(input)
}

// PatternTokenizer splits the input on a regex pattern.
type PatternTokenizer struct {
	Pattern string
	re      *regexp.Regexp
}

func (t *PatternTokenizer) Tokenize(input string) []Token {
	if t.re == nil {
		var err error
		t.re, err = regexp.Compile(t.Pattern)
		if err != nil {
			// Fall back to whitespace split.
			return analyzeWhitespace(input)
		}
	}
	parts := t.re.Split(input, -1)
	var tokens []Token
	pos := 0
	offset := 0
	for _, part := range parts {
		if part == "" {
			continue
		}
		idx := strings.Index(input[offset:], part)
		if idx < 0 {
			continue
		}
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

// NGramTokenizer generates n-grams of lengths between MinGram and MaxGram.
type NGramTokenizer struct {
	MinGram int
	MaxGram int
}

func (t NGramTokenizer) Tokenize(input string) []Token {
	runes := []rune(input)
	n := len(runes)
	var tokens []Token
	pos := 0
	for start := 0; start < n; start++ {
		for size := t.MinGram; size <= t.MaxGram; size++ {
			end := start + size
			if end > n {
				break
			}
			gram := string(runes[start:end])
			// Convert rune offsets to byte offsets.
			byteStart := len(string(runes[:start]))
			byteEnd := byteStart + len(gram)
			tokens = append(tokens, Token{
				Token:       gram,
				StartOffset: byteStart,
				EndOffset:   byteEnd,
				Type:        "word",
				Position:    pos,
			})
			pos++
		}
	}
	return tokens
}

// GetTokenizer returns a Tokenizer by name. Returns StandardTokenizer for unknown names.
func GetTokenizer(name string) Tokenizer {
	switch name {
	case "whitespace":
		return WhitespaceTokenizer{}
	case "simple":
		return SimpleTokenizer{}
	case "keyword":
		return KeywordTokenizer{}
	case "standard", "":
		return StandardTokenizer{}
	default:
		return StandardTokenizer{}
	}
}
