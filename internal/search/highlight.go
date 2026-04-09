package search

import (
	"fmt"
	"strings"
)

// HighlightConfig holds the configuration for highlight generation.
type HighlightConfig struct {
	Fields  map[string]interface{} // field name -> field options (may be nil/empty)
	PreTag  string
	PostTag string
}

// ParseHighlight parses a "highlight" body section into a HighlightConfig.
// Expected shape:
//
//	{
//	  "pre_tags":  ["<em>"],
//	  "post_tags": ["</em>"],
//	  "fields":    {"title": {}, "body": {}}
//	}
func ParseHighlight(raw map[string]interface{}) *HighlightConfig {
	if raw == nil {
		return nil
	}

	cfg := &HighlightConfig{
		PreTag:  "<em>",
		PostTag: "</em>",
		Fields:  make(map[string]interface{}),
	}

	if v, ok := raw["pre_tags"]; ok {
		if arr, ok := v.([]interface{}); ok && len(arr) > 0 {
			if s, ok := arr[0].(string); ok {
				cfg.PreTag = s
			}
		}
	}
	if v, ok := raw["post_tags"]; ok {
		if arr, ok := v.([]interface{}); ok && len(arr) > 0 {
			if s, ok := arr[0].(string); ok {
				cfg.PostTag = s
			}
		}
	}

	if fieldsRaw, ok := raw["fields"]; ok {
		if fieldsMap, ok := fieldsRaw.(map[string]interface{}); ok {
			for fieldName, fieldOpts := range fieldsMap {
				cfg.Fields[fieldName] = fieldOpts
			}
		}
	}

	if len(cfg.Fields) == 0 {
		return nil
	}
	return cfg
}

// ExtractQueryTerms attempts to pull plain-text query terms from a query body.
// It handles the common cases: match, match_phrase, multi_match, query_string.
func ExtractQueryTerms(queryRaw interface{}) []string {
	queryMap, ok := queryRaw.(map[string]interface{})
	if !ok {
		return nil
	}

	var terms []string
	for queryType, value := range queryMap {
		switch queryType {
		case "match", "match_phrase":
			if fieldMap, ok := value.(map[string]interface{}); ok {
				for _, v := range fieldMap {
					switch tv := v.(type) {
					case string:
						terms = append(terms, strings.Fields(tv)...)
					case map[string]interface{}:
						if q, ok := tv["query"].(string); ok {
							terms = append(terms, strings.Fields(q)...)
						}
					}
				}
			}
		case "multi_match", "query_string", "simple_query_string":
			if bodyMap, ok := value.(map[string]interface{}); ok {
				if q, ok := bodyMap["query"].(string); ok {
					terms = append(terms, strings.Fields(q)...)
				}
			}
		}
	}
	return terms
}

// GenerateHighlights produces highlight snippets for each configured field.
// For each field in config.Fields, it looks up the field value in source,
// finds occurrences of any queryTerm (case-insensitive), and wraps them
// in PreTag/PostTag. Returns nil if no highlights were generated.
func GenerateHighlights(source map[string]interface{}, queryTerms []string, config *HighlightConfig) map[string][]string {
	if config == nil || len(config.Fields) == 0 || len(queryTerms) == 0 || source == nil {
		return nil
	}

	result := make(map[string][]string)

	for fieldName := range config.Fields {
		rawVal, ok := source[fieldName]
		if !ok {
			continue
		}

		fieldText := fmt.Sprintf("%v", rawVal)
		if fieldText == "" {
			continue
		}

		highlighted := highlightText(fieldText, queryTerms, config.PreTag, config.PostTag)
		if highlighted != fieldText {
			result[fieldName] = []string{highlighted}
		}
	}

	if len(result) == 0 {
		return nil
	}
	return result
}

// highlightText wraps occurrences of any term (case-insensitive) in the text
// with preTag/postTag. Returns the original text if no matches found.
func highlightText(text string, terms []string, preTag, postTag string) string {
	lower := strings.ToLower(text)
	type match struct {
		start, end int
	}
	var matches []match

	for _, term := range terms {
		if term == "" {
			continue
		}
		lowerTerm := strings.ToLower(term)
		searchFrom := 0
		for {
			idx := strings.Index(lower[searchFrom:], lowerTerm)
			if idx < 0 {
				break
			}
			abs := searchFrom + idx
			matches = append(matches, match{abs, abs + len(term)})
			searchFrom = abs + len(term)
		}
	}

	if len(matches) == 0 {
		return text
	}

	// Sort matches by start position and merge overlaps.
	// Simple insertion sort since we expect few terms.
	for i := 1; i < len(matches); i++ {
		for j := i; j > 0 && matches[j].start < matches[j-1].start; j-- {
			matches[j], matches[j-1] = matches[j-1], matches[j]
		}
	}

	// Merge overlapping/adjacent ranges.
	merged := []match{matches[0]}
	for _, m := range matches[1:] {
		last := &merged[len(merged)-1]
		if m.start <= last.end {
			if m.end > last.end {
				last.end = m.end
			}
		} else {
			merged = append(merged, m)
		}
	}

	// Build the result string.
	var sb strings.Builder
	pos := 0
	for _, m := range merged {
		sb.WriteString(text[pos:m.start])
		sb.WriteString(preTag)
		sb.WriteString(text[m.start:m.end])
		sb.WriteString(postTag)
		pos = m.end
	}
	sb.WriteString(text[pos:])
	return sb.String()
}
