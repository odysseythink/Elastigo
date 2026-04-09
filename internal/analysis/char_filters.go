package analysis

import (
	"regexp"
	"strings"
)

// CharFilter applies character-level transformations to input text before tokenization.
type CharFilter interface {
	Filter(input string) string
}

// HTMLStripCharFilter removes HTML tags from input.
type HTMLStripCharFilter struct{}

var htmlTagRe = regexp.MustCompile(`<[^>]*>`)

func (f HTMLStripCharFilter) Filter(input string) string {
	return htmlTagRe.ReplaceAllString(input, "")
}

// MappingCharFilter replaces strings according to a Mappings map.
type MappingCharFilter struct {
	Mappings map[string]string
}

func (f MappingCharFilter) Filter(input string) string {
	for from, to := range f.Mappings {
		input = strings.ReplaceAll(input, from, to)
	}
	return input
}

// PatternReplaceCharFilter replaces occurrences of Pattern with Replacement.
type PatternReplaceCharFilter struct {
	Pattern     string
	Replacement string
	re          *regexp.Regexp
}

func (f *PatternReplaceCharFilter) Filter(input string) string {
	if f.re == nil {
		var err error
		f.re, err = regexp.Compile(f.Pattern)
		if err != nil {
			return input
		}
	}
	return f.re.ReplaceAllString(input, f.Replacement)
}
