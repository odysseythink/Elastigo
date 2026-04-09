package agg

import (
	"fmt"
	"time"
)

// ---------------------------------------------------------------------------
// DateRangeAgg — buckets docs by date ranges [{from, to}].
// ---------------------------------------------------------------------------

type dateRangeBucket struct {
	From  *time.Time
	To    *time.Time
	Key   string
	count int64
}

type DateRangeAgg struct {
	Field   string
	buckets []dateRangeBucket
}

var dateFormats = []string{
	time.RFC3339,
	"2006-01-02T15:04:05Z",
	"2006-01-02T15:04:05",
	"2006-01-02",
}

func parseDate(s string) (time.Time, bool) {
	for _, layout := range dateFormats {
		if t, err := time.Parse(layout, s); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}

func parseDateRangeAgg(params map[string]interface{}) (*DateRangeAgg, error) {
	field, _ := params["field"].(string)
	if field == "" {
		return nil, fmt.Errorf("date_range aggregation requires 'field'")
	}
	rawRanges, ok := params["ranges"].([]interface{})
	if !ok || len(rawRanges) == 0 {
		return nil, fmt.Errorf("date_range aggregation requires 'ranges'")
	}

	buckets := make([]dateRangeBucket, 0, len(rawRanges))
	for _, r := range rawRanges {
		rm, ok := r.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("each date range entry must be an object")
		}
		var b dateRangeBucket
		if fromStr, ok := rm["from"].(string); ok {
			if t, ok2 := parseDate(fromStr); ok2 {
				b.From = &t
			}
		}
		if toStr, ok := rm["to"].(string); ok {
			if t, ok2 := parseDate(toStr); ok2 {
				b.To = &t
			}
		}
		if keyStr, ok := rm["key"].(string); ok {
			b.Key = keyStr
		} else {
			fromPart := "*"
			if b.From != nil {
				fromPart = b.From.Format("2006-01-02")
			}
			toPart := "*"
			if b.To != nil {
				toPart = b.To.Format("2006-01-02")
			}
			b.Key = fromPart + "-" + toPart
		}
		buckets = append(buckets, b)
	}
	return &DateRangeAgg{Field: field, buckets: buckets}, nil
}

func (d *DateRangeAgg) Type() string { return "date_range" }

func (d *DateRangeAgg) Process(doc map[string]interface{}) {
	raw, ok := doc[d.Field]
	if !ok {
		return
	}
	var docTime time.Time
	switch v := raw.(type) {
	case string:
		t, ok2 := parseDate(v)
		if !ok2 {
			return
		}
		docTime = t
	case time.Time:
		docTime = v
	default:
		return
	}

	for i := range d.buckets {
		b := &d.buckets[i]
		if b.From != nil && docTime.Before(*b.From) {
			continue
		}
		if b.To != nil && !docTime.Before(*b.To) {
			continue
		}
		b.count++
	}
}

func (d *DateRangeAgg) Result() map[string]interface{} {
	buckets := make([]map[string]interface{}, len(d.buckets))
	for i, b := range d.buckets {
		m := map[string]interface{}{
			"key":       b.Key,
			"doc_count": b.count,
		}
		if b.From != nil {
			m["from"] = b.From.Format(time.RFC3339)
		}
		if b.To != nil {
			m["to"] = b.To.Format(time.RFC3339)
		}
		buckets[i] = m
	}
	return map[string]interface{}{"buckets": buckets}
}

// ---------------------------------------------------------------------------
// IpRangeAgg — buckets by IP string ranges (simplified: string comparison).
// ---------------------------------------------------------------------------

type ipRangeBucket struct {
	From  *string
	To    *string
	Key   string
	count int64
}

type IpRangeAgg struct {
	Field   string
	buckets []ipRangeBucket
}

func parseIpRangeAgg(params map[string]interface{}) (*IpRangeAgg, error) {
	field, _ := params["field"].(string)
	if field == "" {
		return nil, fmt.Errorf("ip_range aggregation requires 'field'")
	}
	rawRanges, ok := params["ranges"].([]interface{})
	if !ok || len(rawRanges) == 0 {
		return nil, fmt.Errorf("ip_range aggregation requires 'ranges'")
	}

	buckets := make([]ipRangeBucket, 0, len(rawRanges))
	for _, r := range rawRanges {
		rm, ok := r.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("each ip range entry must be an object")
		}
		var b ipRangeBucket
		if s, ok := rm["from"].(string); ok {
			b.From = &s
		}
		if s, ok := rm["to"].(string); ok {
			b.To = &s
		}
		if key, ok := rm["key"].(string); ok {
			b.Key = key
		} else {
			fromPart := "*"
			if b.From != nil {
				fromPart = *b.From
			}
			toPart := "*"
			if b.To != nil {
				toPart = *b.To
			}
			b.Key = fromPart + "-" + toPart
		}
		buckets = append(buckets, b)
	}
	return &IpRangeAgg{Field: field, buckets: buckets}, nil
}

func (ip *IpRangeAgg) Type() string { return "ip_range" }

func (ip *IpRangeAgg) Process(doc map[string]interface{}) {
	raw, ok := doc[ip.Field]
	if !ok {
		return
	}
	val := fmt.Sprintf("%v", raw)
	for i := range ip.buckets {
		b := &ip.buckets[i]
		if b.From != nil && val < *b.From {
			continue
		}
		if b.To != nil && val >= *b.To {
			continue
		}
		b.count++
	}
}

func (ip *IpRangeAgg) Result() map[string]interface{} {
	buckets := make([]map[string]interface{}, len(ip.buckets))
	for i, b := range ip.buckets {
		m := map[string]interface{}{
			"key":       b.Key,
			"doc_count": b.count,
		}
		if b.From != nil {
			m["from"] = *b.From
		}
		if b.To != nil {
			m["to"] = *b.To
		}
		buckets[i] = m
	}
	return map[string]interface{}{"buckets": buckets}
}
