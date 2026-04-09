package mapping

import "testing"

func TestFieldTypeString(t *testing.T) {
	tests := []struct {
		ft   FieldType
		want string
	}{
		{FieldTypeText, "text"},
		{FieldTypeKeyword, "keyword"},
		{FieldTypeLong, "long"},
		{FieldTypeDouble, "double"},
		{FieldTypeDate, "date"},
		{FieldTypeBoolean, "boolean"},
		{FieldTypeIP, "ip"},
		{FieldTypeGeoPoint, "geo_point"},
		{FieldTypeObject, "object"},
	}
	for _, tt := range tests {
		if got := tt.ft.String(); got != tt.want {
			t.Errorf("FieldType(%d).String() = %s, want %s", tt.ft, got, tt.want)
		}
	}
}

func TestFieldTypeFromString(t *testing.T) {
	tests := []struct {
		input string
		want  FieldType
		ok    bool
	}{
		{"text", FieldTypeText, true},
		{"keyword", FieldTypeKeyword, true},
		{"long", FieldTypeLong, true},
		{"integer", FieldTypeInteger, true},
		{"double", FieldTypeDouble, true},
		{"float", FieldTypeFloat, true},
		{"date", FieldTypeDate, true},
		{"boolean", FieldTypeBoolean, true},
		{"ip", FieldTypeIP, true},
		{"geo_point", FieldTypeGeoPoint, true},
		{"object", FieldTypeObject, true},
		{"unknown_type", 0, false},
	}
	for _, tt := range tests {
		got, ok := FieldTypeFromString(tt.input)
		if ok != tt.ok {
			t.Errorf("FieldTypeFromString(%q) ok = %v, want %v", tt.input, ok, tt.ok)
		}
		if ok && got != tt.want {
			t.Errorf("FieldTypeFromString(%q) = %v, want %v", tt.input, got, tt.want)
		}
	}
}

func TestFieldTypeIsNumeric(t *testing.T) {
	numerics := []FieldType{FieldTypeLong, FieldTypeInteger, FieldTypeShort, FieldTypeByte, FieldTypeDouble, FieldTypeFloat, FieldTypeHalfFloat}
	for _, ft := range numerics {
		if !ft.IsNumeric() {
			t.Errorf("%s should be numeric", ft)
		}
	}
	nonNumerics := []FieldType{FieldTypeText, FieldTypeKeyword, FieldTypeDate, FieldTypeBoolean}
	for _, ft := range nonNumerics {
		if ft.IsNumeric() {
			t.Errorf("%s should not be numeric", ft)
		}
	}
}
