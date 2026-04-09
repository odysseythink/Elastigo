package agg

import "math"

// ---------------------------------------------------------------------------
// GeoBoundsAgg — bounding box of all geo_point values {lat, lon}.
// ---------------------------------------------------------------------------

type GeoBoundsAgg struct {
	Field    string
	minLat   float64
	maxLat   float64
	minLon   float64
	maxLon   float64
	hasValue bool
}

func parseGeoBoundsAgg(params map[string]interface{}) (*GeoBoundsAgg, error) {
	field, _ := params["field"].(string)
	return &GeoBoundsAgg{Field: field}, nil
}

func (g *GeoBoundsAgg) Type() string { return "geo_bounds" }

func (g *GeoBoundsAgg) Process(doc map[string]interface{}) {
	raw, ok := doc[g.Field]
	if !ok {
		return
	}
	lat, lon, ok2 := extractGeoPoint(raw)
	if !ok2 {
		return
	}
	if !g.hasValue {
		g.minLat, g.maxLat = lat, lat
		g.minLon, g.maxLon = lon, lon
		g.hasValue = true
	} else {
		if lat < g.minLat {
			g.minLat = lat
		}
		if lat > g.maxLat {
			g.maxLat = lat
		}
		if lon < g.minLon {
			g.minLon = lon
		}
		if lon > g.maxLon {
			g.maxLon = lon
		}
	}
}

func (g *GeoBoundsAgg) Result() map[string]interface{} {
	if !g.hasValue {
		return map[string]interface{}{"bounds": nil}
	}
	return map[string]interface{}{
		"bounds": map[string]interface{}{
			"top_left": map[string]interface{}{
				"lat": g.maxLat,
				"lon": g.minLon,
			},
			"bottom_right": map[string]interface{}{
				"lat": g.minLat,
				"lon": g.maxLon,
			},
		},
	}
}

// ---------------------------------------------------------------------------
// GeoCentroidAgg — average lat/lon across all docs.
// ---------------------------------------------------------------------------

type GeoCentroidAgg struct {
	Field    string
	sumLat   float64
	sumLon   float64
	count    int64
}

func parseGeoCentroidAgg(params map[string]interface{}) (*GeoCentroidAgg, error) {
	field, _ := params["field"].(string)
	return &GeoCentroidAgg{Field: field}, nil
}

func (g *GeoCentroidAgg) Type() string { return "geo_centroid" }

func (g *GeoCentroidAgg) Process(doc map[string]interface{}) {
	raw, ok := doc[g.Field]
	if !ok {
		return
	}
	lat, lon, ok2 := extractGeoPoint(raw)
	if !ok2 {
		return
	}
	g.sumLat += lat
	g.sumLon += lon
	g.count++
}

func (g *GeoCentroidAgg) Result() map[string]interface{} {
	if g.count == 0 {
		return map[string]interface{}{"location": nil, "count": int64(0)}
	}
	return map[string]interface{}{
		"location": map[string]interface{}{
			"lat": g.sumLat / float64(g.count),
			"lon": g.sumLon / float64(g.count),
		},
		"count": g.count,
	}
}

// ---------------------------------------------------------------------------
// extractGeoPoint — parse {lat, lon} from map or [lon, lat] array.
// ---------------------------------------------------------------------------

func extractGeoPoint(raw interface{}) (lat, lon float64, ok bool) {
	switch v := raw.(type) {
	case map[string]interface{}:
		latV, ok1 := toFloat64(v["lat"])
		lonV, ok2 := toFloat64(v["lon"])
		if ok1 && ok2 {
			return latV, lonV, true
		}
	case []interface{}:
		// GeoJSON order: [lon, lat]
		if len(v) >= 2 {
			lonV, ok1 := toFloat64(v[0])
			latV, ok2 := toFloat64(v[1])
			if ok1 && ok2 {
				return latV, lonV, true
			}
		}
	}
	return 0, 0, false
}

// ---------------------------------------------------------------------------
// GeoDistanceAggregation — stub (returns empty buckets).
// ---------------------------------------------------------------------------

type GeoDistanceAggregation struct{}

func parseGeoDistanceAggregation(_ map[string]interface{}) (*GeoDistanceAggregation, error) {
	return &GeoDistanceAggregation{}, nil
}

func (g *GeoDistanceAggregation) Type() string                     { return "geo_distance" }
func (g *GeoDistanceAggregation) Process(_ map[string]interface{}) {}
func (g *GeoDistanceAggregation) Result() map[string]interface{} {
	return map[string]interface{}{"buckets": []map[string]interface{}{}}
}

// ---------------------------------------------------------------------------
// GeoHashGridAgg — stub (returns empty buckets).
// ---------------------------------------------------------------------------

type GeoHashGridAgg struct{}

func parseGeoHashGridAgg(_ map[string]interface{}) (*GeoHashGridAgg, error) {
	return &GeoHashGridAgg{}, nil
}

func (g *GeoHashGridAgg) Type() string                     { return "geohash_grid" }
func (g *GeoHashGridAgg) Process(_ map[string]interface{}) {}
func (g *GeoHashGridAgg) Result() map[string]interface{} {
	return map[string]interface{}{"buckets": []map[string]interface{}{}}
}

// ---------------------------------------------------------------------------
// GeoTileGridAgg — stub (returns empty buckets).
// ---------------------------------------------------------------------------

type GeoTileGridAgg struct{}

func parseGeoTileGridAgg(_ map[string]interface{}) (*GeoTileGridAgg, error) {
	return &GeoTileGridAgg{}, nil
}

func (g *GeoTileGridAgg) Type() string                     { return "geotile_grid" }
func (g *GeoTileGridAgg) Process(_ map[string]interface{}) {}
func (g *GeoTileGridAgg) Result() map[string]interface{} {
	return map[string]interface{}{"buckets": []map[string]interface{}{}}
}

// Ensure math is used (for future extensions); suppress unused import.
var _ = math.NaN
