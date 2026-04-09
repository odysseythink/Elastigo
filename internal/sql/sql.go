package sql

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// TranslateResult holds the translated Elasticsearch query DSL.
type TranslateResult struct {
	Size  int                    `json:"size"`
	Query map[string]interface{} `json:"query"`
}

var (
	// SELECT ... FROM ... WHERE field='value' LIMIT n
	selectRe = regexp.MustCompile(`(?i)SELECT\s+(.+?)\s+FROM\s+(\S+)(?:\s+WHERE\s+(.+?))?(?:\s+LIMIT\s+(\d+))?$`)
	// WHERE field='value' (term)
	termWhereRe = regexp.MustCompile(`(?i)^(\w+)\s*=\s*'([^']*)'$`)
	// WHERE field LIKE '%pattern%' (wildcard)
	likeWhereRe = regexp.MustCompile(`(?i)^(\w+)\s+LIKE\s+'([^']*)'$`)
)

// Translate parses a simple SQL SELECT statement and returns the ES query DSL.
func Translate(sqlQuery string) (*TranslateResult, error) {
	sqlQuery = strings.TrimSpace(sqlQuery)
	if sqlQuery == "" {
		return nil, fmt.Errorf("empty SQL query")
	}

	m := selectRe.FindStringSubmatch(sqlQuery)
	if m == nil {
		return nil, fmt.Errorf("unsupported SQL: must be SELECT ... FROM ... [WHERE ...] [LIMIT n]")
	}

	// m[1] = columns, m[2] = table, m[3] = where clause, m[4] = limit
	wherePart := strings.TrimSpace(m[3])
	limitPart := strings.TrimSpace(m[4])

	size := 10
	if limitPart != "" {
		n, err := strconv.Atoi(limitPart)
		if err == nil && n >= 0 {
			size = n
		}
	}

	var query map[string]interface{}

	if wherePart == "" {
		query = map[string]interface{}{
			"match_all": map[string]interface{}{},
		}
	} else if tm := termWhereRe.FindStringSubmatch(wherePart); tm != nil {
		field := tm[1]
		value := tm[2]
		query = map[string]interface{}{
			"term": map[string]interface{}{
				field: map[string]interface{}{"value": value},
			},
		}
	} else if lm := likeWhereRe.FindStringSubmatch(wherePart); lm != nil {
		field := lm[1]
		pattern := lm[2]
		// Convert SQL LIKE pattern to ES wildcard pattern:
		// % -> *  and _ -> ?
		esPattern := strings.ReplaceAll(pattern, "%", "*")
		esPattern = strings.ReplaceAll(esPattern, "_", "?")
		query = map[string]interface{}{
			"wildcard": map[string]interface{}{
				field: map[string]interface{}{"value": esPattern},
			},
		}
	} else {
		return nil, fmt.Errorf("unsupported WHERE clause: %s", wherePart)
	}

	return &TranslateResult{
		Size:  size,
		Query: query,
	}, nil
}
