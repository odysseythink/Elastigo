package search

import (
	"fmt"

	"github.com/blugelabs/bluge"
	"github.com/odysseythink/Elastigo/internal/script"
)

// ScriptQuery approximates a script query with match_all.
// Source exposes the raw Painless source so callers can post-filter results.
type ScriptQuery struct {
	Script map[string]interface{}
	Source string // extracted "source" field from the script object
}

func parseScriptQuery(body map[string]interface{}) (*ScriptQuery, error) {
	scriptRaw, ok := body["script"]
	if !ok {
		return nil, fmt.Errorf("script query requires a script")
	}
	scriptMap, ok := scriptRaw.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("script query script must be an object")
	}
	q := &ScriptQuery{Script: scriptMap}
	if src, ok := scriptMap["source"].(string); ok {
		q.Source = src
	}
	return q, nil
}

// PostFilter evaluates the stored script source against the given doc and params.
// Returns true if the doc passes the filter (or if no source is set).
func (q *ScriptQuery) PostFilter(doc map[string]interface{}, params map[string]interface{}) (bool, error) {
	if q.Source == "" {
		return true, nil
	}
	return script.EvalBool(q.Source, doc, params)
}

func (q *ScriptQuery) Type() string { return "script" }

func (q *ScriptQuery) ToBluge() (bluge.Query, error) {
	// Scripting is not supported in Bluge; approximate with match_all.
	return bluge.NewMatchAllQuery(), nil
}

// ScriptScoreQuery wraps a query and adds script-based scoring.
// ScoreSource exposes the Painless source so callers can apply post-scoring.
// ToBluge delegates to the inner query (native script scoring is not supported).
type ScriptScoreQuery struct {
	InnerQuery  Query
	Script      map[string]interface{}
	ScoreSource string // extracted "source" field from the script object
}

func parseScriptScoreQuery(body map[string]interface{}) (*ScriptScoreQuery, error) {
	queryRaw, ok := body["query"]
	if !ok {
		return nil, fmt.Errorf("script_score query requires a query")
	}
	queryMap, ok := queryRaw.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("script_score query must be an object")
	}
	inner, err := ParseQuery(queryMap)
	if err != nil {
		return nil, fmt.Errorf("script_score query: %w", err)
	}
	q := &ScriptScoreQuery{InnerQuery: inner}
	if scriptRaw, ok := body["script"]; ok {
		if scriptMap, ok := scriptRaw.(map[string]interface{}); ok {
			q.Script = scriptMap
			if src, ok := scriptMap["source"].(string); ok {
				q.ScoreSource = src
			}
		}
	}
	return q, nil
}

func (q *ScriptScoreQuery) Type() string { return "script_score" }

func (q *ScriptScoreQuery) ToBluge() (bluge.Query, error) {
	// Script scoring not supported natively; delegate to inner query.
	return q.InnerQuery.ToBluge()
}

// ComputeScore evaluates the score script against the given doc and params.
// Returns the float64 score, or 0 if no source is set.
func (q *ScriptScoreQuery) ComputeScore(doc map[string]interface{}, params map[string]interface{}) (float64, error) {
	if q.ScoreSource == "" {
		return 0, nil
	}
	return script.EvalFloat64(q.ScoreSource, doc, params)
}
