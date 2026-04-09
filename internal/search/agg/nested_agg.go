package agg

// ---------------------------------------------------------------------------
// NestedAgg — counts docs in a nested path (flat doc model: just counts docs).
// ---------------------------------------------------------------------------

type NestedAgg struct {
	Path  string
	count int64
}

func parseNestedAgg(params map[string]interface{}) (*NestedAgg, error) {
	path, _ := params["path"].(string)
	return &NestedAgg{Path: path}, nil
}

func (n *NestedAgg) Type() string                       { return "nested" }
func (n *NestedAgg) Process(_ map[string]interface{})   { n.count++ }
func (n *NestedAgg) Result() map[string]interface{} {
	return map[string]interface{}{"doc_count": n.count}
}

// ---------------------------------------------------------------------------
// ReverseNestedAgg — counts docs from nested back to parent (just counts docs).
// ---------------------------------------------------------------------------

type ReverseNestedAgg struct {
	count int64
}

func parseReverseNestedAgg(_ map[string]interface{}) (*ReverseNestedAgg, error) {
	return &ReverseNestedAgg{}, nil
}

func (r *ReverseNestedAgg) Type() string                       { return "reverse_nested" }
func (r *ReverseNestedAgg) Process(_ map[string]interface{})   { r.count++ }
func (r *ReverseNestedAgg) Result() map[string]interface{} {
	return map[string]interface{}{"doc_count": r.count}
}
