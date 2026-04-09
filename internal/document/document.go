package document

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/odysseythink/Elastigo/internal/mapping"
)

type Document struct {
	ID      string
	Index   string
	Source  map[string]interface{}
	Version int64
}

type BlugeField struct {
	Name  string
	Type  mapping.FieldType
	Value interface{}
}

func New(id, index string, source map[string]interface{}) *Document {
	if id == "" {
		id = generateID()
	}
	return &Document{
		ID:      id,
		Index:   index,
		Source:  source,
		Version: 1,
	}
}

func generateID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func FlattenSource(source map[string]interface{}) map[string]interface{} {
	flat := make(map[string]interface{})
	flattenRecursive("", source, flat)
	return flat
}

func flattenRecursive(prefix string, src map[string]interface{}, flat map[string]interface{}) {
	for k, v := range src {
		key := k
		if prefix != "" {
			key = prefix + "." + k
		}
		switch val := v.(type) {
		case map[string]interface{}:
			flattenRecursive(key, val, flat)
		default:
			flat[key] = v
			_ = val
		}
	}
}

func (d *Document) ToBlugeFields(m *mapping.IndexMapping) []BlugeField {
	flat := FlattenSource(d.Source)
	var fields []BlugeField

	for name, value := range flat {
		fd, ok := m.GetField(name)
		if !ok {
			if m.Dynamic {
				ft := mapping.DynamicDetect(value)
				fd = mapping.FieldDef{Type: ft}
				m.AddField(name, fd)
			} else {
				continue
			}
		}
		fields = append(fields, BlugeField{
			Name:  name,
			Type:  fd.Type,
			Value: value,
		})
	}

	return fields
}

func (d *Document) SourceJSON() ([]byte, error) {
	return json.Marshal(d.Source)
}

func ValueToString(ft mapping.FieldType, value interface{}) string {
	switch ft {
	case mapping.FieldTypeBoolean:
		switch v := value.(type) {
		case bool:
			return strconv.FormatBool(v)
		case string:
			return v
		}
	case mapping.FieldTypeLong, mapping.FieldTypeInteger, mapping.FieldTypeShort, mapping.FieldTypeByte:
		switch v := value.(type) {
		case float64:
			return strconv.FormatInt(int64(v), 10)
		case string:
			return v
		}
	case mapping.FieldTypeDouble, mapping.FieldTypeFloat, mapping.FieldTypeHalfFloat:
		switch v := value.(type) {
		case float64:
			return strconv.FormatFloat(v, 'f', -1, 64)
		case string:
			return v
		}
	case mapping.FieldTypeDate:
		switch v := value.(type) {
		case string:
			return v
		case float64:
			t := time.UnixMilli(int64(v))
			return t.UTC().Format(time.RFC3339Nano)
		}
	}
	return fmt.Sprintf("%v", value)
}
