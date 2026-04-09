package agg

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
)

// DateHistogramAgg handles the date_histogram bucket aggregation.
type DateHistogramAgg struct {
	Field            string
	CalendarInterval string
	FixedInterval    string
	buckets          map[string]int64
}

func parseDateHistogramAgg(params map[string]interface{}) (*DateHistogramAgg, error) {
	field, _ := params["field"].(string)
	if field == "" {
		return nil, fmt.Errorf("date_histogram aggregation requires 'field'")
	}
	a := &DateHistogramAgg{Field: field, buckets: make(map[string]int64)}
	if v, ok := params["calendar_interval"].(string); ok {
		a.CalendarInterval = v
	} else if v, ok := params["fixed_interval"].(string); ok {
		a.FixedInterval = v
	} else if v, ok := params["interval"].(string); ok {
		// legacy
		a.CalendarInterval = v
	}
	return a, nil
}

func (d *DateHistogramAgg) Type() string { return "date_histogram" }

func (d *DateHistogramAgg) Process(doc map[string]interface{}) {
	raw, ok := doc[d.Field]
	if !ok {
		return
	}

	var t time.Time
	switch v := raw.(type) {
	case string:
		parsed, err := time.Parse(time.RFC3339, v)
		if err != nil {
			// try without timezone
			parsed, err = time.Parse("2006-01-02T15:04:05", v)
			if err != nil {
				return
			}
		}
		t = parsed.UTC()
	case float64:
		// epoch millis
		sec := int64(v) / 1000
		ms := int64(v) % 1000
		t = time.Unix(sec, ms*int64(time.Millisecond)).UTC()
	case int64:
		sec := v / 1000
		ms := v % 1000
		t = time.Unix(sec, ms*int64(time.Millisecond)).UTC()
	default:
		return
	}

	interval := d.CalendarInterval
	if interval == "" {
		interval = d.FixedInterval
	}

	truncated := truncateTime(t, interval)
	key := truncated.Format(time.RFC3339)
	d.buckets[key]++
}

func truncateTime(t time.Time, interval string) time.Time {
	switch strings.ToLower(interval) {
	case "year", "1y":
		return time.Date(t.Year(), 1, 1, 0, 0, 0, 0, t.Location())
	case "quarter", "1q":
		month := t.Month()
		startMonth := ((int(month)-1)/3)*3 + 1
		return time.Date(t.Year(), time.Month(startMonth), 1, 0, 0, 0, 0, t.Location())
	case "month", "1M":
		return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, t.Location())
	case "week", "1w":
		// truncate to Monday of the week
		weekday := int(t.Weekday())
		if weekday == 0 {
			weekday = 7
		}
		monday := t.AddDate(0, 0, -(weekday - 1))
		return time.Date(monday.Year(), monday.Month(), monday.Day(), 0, 0, 0, 0, t.Location())
	case "day", "1d":
		return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
	case "hour", "1h":
		return time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), 0, 0, 0, t.Location())
	case "minute", "1m":
		return time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), 0, 0, t.Location())
	default:
		// Try to parse fixed intervals like "30m", "1h", "7d"
		dur, err := parseFixedInterval(interval)
		if err == nil {
			truncMs := t.UnixMilli() / dur.Milliseconds() * dur.Milliseconds()
			return time.UnixMilli(truncMs).UTC()
		}
		return t
	}
}

func parseFixedInterval(s string) (time.Duration, error) {
	if len(s) < 2 {
		return 0, fmt.Errorf("invalid interval: %s", s)
	}
	unit := s[len(s)-1:]
	numStr := s[:len(s)-1]
	n, err := strconv.ParseInt(numStr, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid interval number: %s", numStr)
	}
	switch unit {
	case "m":
		return time.Duration(n) * time.Minute, nil
	case "h":
		return time.Duration(n) * time.Hour, nil
	case "d":
		return time.Duration(n) * 24 * time.Hour, nil
	case "s":
		return time.Duration(n) * time.Second, nil
	}
	return 0, fmt.Errorf("unknown unit: %s", unit)
}

func (d *DateHistogramAgg) Result() map[string]interface{} {
	keys := make([]string, 0, len(d.buckets))
	for k := range d.buckets {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	buckets := make([]map[string]interface{}, 0, len(keys))
	for _, k := range keys {
		t, err := time.Parse(time.RFC3339, k)
		if err != nil {
			continue
		}
		buckets = append(buckets, map[string]interface{}{
			"key_as_string": k,
			"key":           t.UnixMilli(),
			"doc_count":     d.buckets[k],
		})
	}

	return map[string]interface{}{
		"buckets": buckets,
	}
}
