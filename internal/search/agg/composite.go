package agg

import (
	"fmt"
	"sort"
	"strings"
)

// CompositeAgg builds composite keys from multiple source fields and counts documents per key.
type CompositeAgg struct {
	Sources  []compositeSource
	buckets  map[string]int64
}

type compositeSource struct {
	Name  string
	Field string
}

func parseCompositeAgg(params map[string]interface{}) (*CompositeAgg, error) {
	rawSources, ok := params["sources"].([]interface{})
	if !ok {
		return nil, fmt.Errorf("composite aggregation requires 'sources' array")
	}

	sources := make([]compositeSource, 0, len(rawSources))
	for _, s := range rawSources {
		sm, ok := s.(map[string]interface{})
		if !ok {
			continue
		}
		for name, def := range sm {
			dm, ok := def.(map[string]interface{})
			if !ok {
				continue
			}
			// Support terms source type
			for _, v := range dm {
				if vm, ok := v.(map[string]interface{}); ok {
					field, _ := vm["field"].(string)
					if field != "" {
						sources = append(sources, compositeSource{Name: name, Field: field})
					}
				}
			}
		}
	}

	return &CompositeAgg{
		Sources: sources,
		buckets: make(map[string]int64),
	}, nil
}

func (c *CompositeAgg) Type() string { return "composite" }

func (c *CompositeAgg) Process(doc map[string]interface{}) {
	parts := make([]string, 0, len(c.Sources))
	for _, src := range c.Sources {
		val, ok := doc[src.Field]
		if !ok {
			parts = append(parts, "")
		} else {
			parts = append(parts, fmt.Sprintf("%v", val))
		}
	}
	key := strings.Join(parts, "|")
	c.buckets[key]++
}

func (c *CompositeAgg) Result() map[string]interface{} {
	type kv struct {
		key   string
		count int64
	}
	pairs := make([]kv, 0, len(c.buckets))
	for k, v := range c.buckets {
		pairs = append(pairs, kv{k, v})
	}
	sort.Slice(pairs, func(i, j int) bool {
		return pairs[i].key < pairs[j].key
	})

	buckets := make([]map[string]interface{}, 0, len(pairs))
	for _, p := range pairs {
		parts := strings.SplitN(p.key, "|", len(c.Sources))
		key := make(map[string]interface{}, len(c.Sources))
		for i, src := range c.Sources {
			if i < len(parts) {
				key[src.Name] = parts[i]
			}
		}
		buckets = append(buckets, map[string]interface{}{
			"key":       key,
			"doc_count": p.count,
		})
	}

	return map[string]interface{}{
		"buckets": buckets,
	}
}
