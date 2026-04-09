package mapping

import (
	"math"
	"regexp"
)

var datePatterns = []*regexp.Regexp{
	regexp.MustCompile(`^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}`),
	regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`),
	regexp.MustCompile(`^\d{4}/\d{2}/\d{2}$`),
}

func DynamicDetect(value interface{}) FieldType {
	switch v := value.(type) {
	case string:
		for _, p := range datePatterns {
			if p.MatchString(v) {
				return FieldTypeDate
			}
		}
		return FieldTypeText
	case float64:
		if v == math.Trunc(v) && v >= math.MinInt64 && v <= math.MaxInt64 {
			return FieldTypeLong
		}
		return FieldTypeDouble
	case bool:
		return FieldTypeBoolean
	case map[string]interface{}:
		return FieldTypeObject
	default:
		return FieldTypeKeyword
	}
}
