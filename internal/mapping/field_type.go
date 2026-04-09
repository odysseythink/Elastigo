package mapping

type FieldType int

const (
	FieldTypeText FieldType = iota + 1
	FieldTypeKeyword
	FieldTypeLong
	FieldTypeInteger
	FieldTypeShort
	FieldTypeByte
	FieldTypeDouble
	FieldTypeFloat
	FieldTypeHalfFloat
	FieldTypeDate
	FieldTypeBoolean
	FieldTypeIP
	FieldTypeGeoPoint
	FieldTypeBinary
	FieldTypeObject
	FieldTypeNested
	FieldTypeDenseVector
	FieldTypeSparseVector
)

var fieldTypeNames = map[FieldType]string{
	FieldTypeText:         "text",
	FieldTypeKeyword:      "keyword",
	FieldTypeLong:         "long",
	FieldTypeInteger:      "integer",
	FieldTypeShort:        "short",
	FieldTypeByte:         "byte",
	FieldTypeDouble:       "double",
	FieldTypeFloat:        "float",
	FieldTypeHalfFloat:    "half_float",
	FieldTypeDate:         "date",
	FieldTypeBoolean:      "boolean",
	FieldTypeIP:           "ip",
	FieldTypeGeoPoint:     "geo_point",
	FieldTypeBinary:       "binary",
	FieldTypeObject:       "object",
	FieldTypeNested:       "nested",
	FieldTypeDenseVector:  "dense_vector",
	FieldTypeSparseVector: "sparse_vector",
}

var fieldTypeByName map[string]FieldType

func init() {
	fieldTypeByName = make(map[string]FieldType, len(fieldTypeNames))
	for ft, name := range fieldTypeNames {
		fieldTypeByName[name] = ft
	}
}

func (ft FieldType) String() string {
	if name, ok := fieldTypeNames[ft]; ok {
		return name
	}
	return "unknown"
}

func FieldTypeFromString(s string) (FieldType, bool) {
	ft, ok := fieldTypeByName[s]
	return ft, ok
}

func (ft FieldType) IsNumeric() bool {
	switch ft {
	case FieldTypeLong, FieldTypeInteger, FieldTypeShort, FieldTypeByte,
		FieldTypeDouble, FieldTypeFloat, FieldTypeHalfFloat:
		return true
	}
	return false
}
