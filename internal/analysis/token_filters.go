package analysis

import "strings"

// TokenFilter applies transformations to a slice of tokens.
type TokenFilter interface {
	Filter(tokens []Token) []Token
}

// LowercaseFilter lowercases all token text.
type LowercaseFilter struct{}

func (f LowercaseFilter) Filter(tokens []Token) []Token {
	out := make([]Token, len(tokens))
	for i, t := range tokens {
		t.Token = strings.ToLower(t.Token)
		out[i] = t
	}
	return out
}

// UppercaseFilter uppercases all token text.
type UppercaseFilter struct{}

func (f UppercaseFilter) Filter(tokens []Token) []Token {
	out := make([]Token, len(tokens))
	for i, t := range tokens {
		t.Token = strings.ToUpper(t.Token)
		out[i] = t
	}
	return out
}

// TrimFilter trims leading and trailing whitespace from each token.
type TrimFilter struct{}

func (f TrimFilter) Filter(tokens []Token) []Token {
	out := make([]Token, len(tokens))
	for i, t := range tokens {
		t.Token = strings.TrimSpace(t.Token)
		out[i] = t
	}
	return out
}

// defaultEnglishStopWords is a small set of common English stop words.
var defaultEnglishStopWords = map[string]bool{
	"a": true, "an": true, "the": true, "and": true, "or": true, "but": true,
	"in": true, "on": true, "at": true, "to": true, "for": true, "of": true,
	"is": true, "are": true, "was": true, "were": true, "be": true, "been": true,
	"being": true, "have": true, "has": true, "had": true, "do": true, "does": true,
	"did": true, "will": true, "would": true, "could": true, "should": true,
	"may": true, "might": true, "shall": true, "can": true, "not": true,
	"no": true, "nor": true, "so": true, "yet": true, "both": true, "either": true,
	"neither": true, "each": true, "few": true, "more": true, "most": true,
	"other": true, "some": true, "such": true, "than": true, "too": true,
	"very": true, "just": true, "as": true, "by": true, "from": true, "with": true,
	"about": true, "into": true, "through": true, "during": true, "before": true,
	"after": true, "above": true, "below": true, "between": true, "out": true,
	"up": true, "down": true, "if": true, "then": true, "that": true, "this": true,
	"these": true, "those": true, "it": true, "its": true, "i": true, "me": true,
	"my": true, "we": true, "our": true, "you": true, "your": true, "he": true,
	"him": true, "his": true, "she": true, "her": true, "they": true, "them": true,
	"their": true, "what": true, "which": true, "who": true, "whom": true,
	"when": true, "where": true, "why": true, "how": true, "all": true,
}

// StopFilter removes tokens whose text is in the StopWords set.
// If StopWords is nil, the default English stop words are used.
type StopFilter struct {
	StopWords map[string]bool
}

func (f StopFilter) Filter(tokens []Token) []Token {
	stopWords := f.StopWords
	if stopWords == nil {
		stopWords = defaultEnglishStopWords
	}
	var out []Token
	for _, t := range tokens {
		if !stopWords[strings.ToLower(t.Token)] {
			out = append(out, t)
		}
	}
	return out
}

// LengthFilter removes tokens whose length is outside [Min, Max].
// A Max of 0 means no upper bound.
type LengthFilter struct {
	Min int
	Max int
}

func (f LengthFilter) Filter(tokens []Token) []Token {
	var out []Token
	for _, t := range tokens {
		l := len([]rune(t.Token))
		if l < f.Min {
			continue
		}
		if f.Max > 0 && l > f.Max {
			continue
		}
		out = append(out, t)
	}
	return out
}

// GetTokenFilter returns a TokenFilter by name. Returns nil for unknown names.
func GetTokenFilter(name string) TokenFilter {
	switch name {
	case "lowercase":
		return LowercaseFilter{}
	case "uppercase":
		return UppercaseFilter{}
	case "trim":
		return TrimFilter{}
	case "stop":
		return StopFilter{}
	default:
		return nil
	}
}
