package mapping

import (
	"fmt"
	"sync"
)

type FieldDef struct {
	Type       FieldType
	Dims       int    // for dense_vector fields
	Similarity string // for dense_vector fields: "cosine", "l2_norm", "dot_product"
}

type IndexMapping struct {
	mu      sync.RWMutex
	Fields  map[string]FieldDef
	Dynamic bool
}

func NewIndexMapping() *IndexMapping {
	return &IndexMapping{
		Fields:  make(map[string]FieldDef),
		Dynamic: true,
	}
}

func (m *IndexMapping) AddField(name string, def FieldDef) {
	m.mu.Lock()
	m.Fields[name] = def
	m.mu.Unlock()
}

func (m *IndexMapping) GetField(name string) (FieldDef, bool) {
	m.mu.RLock()
	fd, ok := m.Fields[name]
	m.mu.RUnlock()
	return fd, ok
}

func FromESMapping(raw map[string]interface{}) (*IndexMapping, error) {
	m := NewIndexMapping()

	propsRaw, ok := raw["properties"]
	if !ok {
		return m, nil
	}
	props, ok := propsRaw.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("properties must be an object")
	}

	for name, fieldRaw := range props {
		fieldMap, ok := fieldRaw.(map[string]interface{})
		if !ok {
			continue
		}
		typeStr, _ := fieldMap["type"].(string)
		if typeStr == "" {
			m.AddField(name, FieldDef{Type: FieldTypeObject})
			continue
		}
		ft, ok := FieldTypeFromString(typeStr)
		if !ok {
			return nil, fmt.Errorf("unknown field type %q for field %q", typeStr, name)
		}
		fd := FieldDef{Type: ft}
		if ft == FieldTypeDenseVector {
			if v, ok := fieldMap["dims"]; ok {
				switch n := v.(type) {
				case float64:
					fd.Dims = int(n)
				case int:
					fd.Dims = n
				}
			}
			if v, ok := fieldMap["similarity"].(string); ok {
				fd.Similarity = v
			}
		}
		m.AddField(name, fd)
	}

	if dynRaw, ok := raw["dynamic"]; ok {
		if dynBool, ok := dynRaw.(bool); ok {
			m.Dynamic = dynBool
		}
	}

	return m, nil
}

func (m *IndexMapping) ToESMapping() map[string]interface{} {
	m.mu.RLock()
	defer m.mu.RUnlock()
	props := make(map[string]interface{}, len(m.Fields))
	for name, fd := range m.Fields {
		fieldEntry := map[string]interface{}{
			"type": fd.Type.String(),
		}
		if fd.Type == FieldTypeDenseVector {
			if fd.Dims > 0 {
				fieldEntry["dims"] = fd.Dims
			}
			if fd.Similarity != "" {
				fieldEntry["similarity"] = fd.Similarity
			}
		}
		props[name] = fieldEntry
	}
	return map[string]interface{}{
		"properties": props,
	}
}
