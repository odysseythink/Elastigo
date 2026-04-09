package agg

import "fmt"

// FilterAgg counts all processed docs (simplified: no filter re-evaluation).
type FilterAgg struct {
	count int64
}

func parseFilterAgg(_ map[string]interface{}) (*FilterAgg, error) {
	return &FilterAgg{}, nil
}

func (f *FilterAgg) Type() string { return "filter" }

func (f *FilterAgg) Process(_ map[string]interface{}) {
	f.count++
}

func (f *FilterAgg) Result() map[string]interface{} {
	return map[string]interface{}{"doc_count": f.count}
}

// FiltersAgg holds named buckets and counts all docs per bucket (simplified).
type FiltersAgg struct {
	filterNames []string
	counts      map[string]int64
}

func parseFiltersAgg(params map[string]interface{}) (*FiltersAgg, error) {
	filters, ok := params["filters"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("filters aggregation requires 'filters' map")
	}
	names := make([]string, 0, len(filters))
	counts := make(map[string]int64, len(filters))
	for name := range filters {
		names = append(names, name)
		counts[name] = 0
	}
	return &FiltersAgg{filterNames: names, counts: counts}, nil
}

func (f *FiltersAgg) Type() string { return "filters" }

func (f *FiltersAgg) Process(_ map[string]interface{}) {
	for _, name := range f.filterNames {
		f.counts[name]++
	}
}

func (f *FiltersAgg) Result() map[string]interface{} {
	buckets := make(map[string]interface{}, len(f.filterNames))
	for _, name := range f.filterNames {
		buckets[name] = map[string]interface{}{"doc_count": f.counts[name]}
	}
	return map[string]interface{}{"buckets": buckets}
}

// MissingAgg counts docs where field is absent.
type MissingAgg struct {
	Field string
	count int64
}

func parseMissingAgg(params map[string]interface{}) (*MissingAgg, error) {
	field, _ := params["field"].(string)
	if field == "" {
		return nil, fmt.Errorf("missing aggregation requires 'field'")
	}
	return &MissingAgg{Field: field}, nil
}

func (m *MissingAgg) Type() string { return "missing" }

func (m *MissingAgg) Process(doc map[string]interface{}) {
	if _, ok := doc[m.Field]; !ok {
		m.count++
	}
}

func (m *MissingAgg) Result() map[string]interface{} {
	return map[string]interface{}{"doc_count": m.count}
}

// GlobalAgg counts all processed docs.
type GlobalAgg struct {
	count int64
}

func parseGlobalAgg(_ map[string]interface{}) (*GlobalAgg, error) {
	return &GlobalAgg{}, nil
}

func (g *GlobalAgg) Type() string { return "global" }

func (g *GlobalAgg) Process(_ map[string]interface{}) {
	g.count++
}

func (g *GlobalAgg) Result() map[string]interface{} {
	return map[string]interface{}{"doc_count": g.count}
}
