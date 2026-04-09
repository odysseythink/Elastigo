package document

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
)

// BulkAction represents a single action in a bulk request.
type BulkAction struct {
	Action string // "index", "create", "update", "delete"
	Index  string
	ID     string
	Source map[string]interface{}
}

// ParseBulkRequest parses an NDJSON bulk request body.
// For index/create/update actions the next line is the document source.
// For delete actions there is no source line.
// If the action line does not specify an index, defaultIndex is used.
func ParseBulkRequest(r io.Reader, defaultIndex string) ([]BulkAction, error) {
	scanner := bufio.NewScanner(r)
	var actions []BulkAction

	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}

		// Parse the action/metadata line.
		var actionLine map[string]map[string]interface{}
		if err := json.Unmarshal(line, &actionLine); err != nil {
			return nil, fmt.Errorf("parse action line: %w", err)
		}

		var action string
		var meta map[string]interface{}
		for k, v := range actionLine {
			action = k
			meta = v
			break
		}

		if action == "" {
			return nil, fmt.Errorf("action line missing action type")
		}

		indexName, _ := meta["_index"].(string)
		if indexName == "" {
			indexName = defaultIndex
		}
		id, _ := meta["_id"].(string)

		ba := BulkAction{
			Action: action,
			Index:  indexName,
			ID:     id,
		}

		// delete has no body; index/create/update require a body line.
		switch action {
		case "index", "create", "update":
			if !scanner.Scan() {
				if err := scanner.Err(); err != nil {
					return nil, fmt.Errorf("read source line: %w", err)
				}
				return nil, fmt.Errorf("missing source line for %s action", action)
			}
			sourceLine := scanner.Bytes()
			var source map[string]interface{}
			if err := json.Unmarshal(sourceLine, &source); err != nil {
				return nil, fmt.Errorf("parse source line for %s: %w", action, err)
			}
			// For update actions, the body is wrapped in a "doc" key.
			if action == "update" {
				if doc, ok := source["doc"].(map[string]interface{}); ok {
					source = doc
				}
			}
			ba.Source = source
		case "delete":
			// no body line
		default:
			return nil, fmt.Errorf("unknown bulk action: %s", action)
		}

		actions = append(actions, ba)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scan bulk body: %w", err)
	}

	return actions, nil
}
