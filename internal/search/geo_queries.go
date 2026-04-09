package search

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/blugelabs/bluge"
)

// GeoDistanceQuery matches documents within a given distance from a geo point.
type GeoDistanceQuery struct {
	Field    string
	Distance string
	Lat      float64
	Lon      float64
}

// parseDistanceKm converts a distance string like "10km", "5mi" to kilometers.
func parseDistanceKm(distance string) (float64, error) {
	distance = strings.TrimSpace(strings.ToLower(distance))
	if strings.HasSuffix(distance, "km") {
		km, err := strconv.ParseFloat(strings.TrimSuffix(distance, "km"), 64)
		if err != nil {
			return 0, fmt.Errorf("invalid distance: %s", distance)
		}
		return km, nil
	}
	if strings.HasSuffix(distance, "mi") {
		mi, err := strconv.ParseFloat(strings.TrimSuffix(distance, "mi"), 64)
		if err != nil {
			return 0, fmt.Errorf("invalid distance: %s", distance)
		}
		return mi * 1.60934, nil
	}
	if strings.HasSuffix(distance, "m") {
		m, err := strconv.ParseFloat(strings.TrimSuffix(distance, "m"), 64)
		if err != nil {
			return 0, fmt.Errorf("invalid distance: %s", distance)
		}
		return m / 1000.0, nil
	}
	return 0, fmt.Errorf("unsupported distance unit in: %s", distance)
}

func parseGeoDistanceQuery(body map[string]interface{}) (*GeoDistanceQuery, error) {
	distance, ok := body["distance"].(string)
	if !ok {
		return nil, fmt.Errorf("geo_distance query requires a distance string")
	}

	// Find the field (any key that is not "distance").
	field := ""
	var lat, lon float64
	for k, v := range body {
		if k == "distance" {
			continue
		}
		field = k
		locMap, ok := v.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("geo_distance location must be an object with lat/lon")
		}
		lat, ok = locMap["lat"].(float64)
		if !ok {
			return nil, fmt.Errorf("geo_distance location requires a numeric lat")
		}
		lon, ok = locMap["lon"].(float64)
		if !ok {
			return nil, fmt.Errorf("geo_distance location requires a numeric lon")
		}
		break
	}
	if field == "" {
		return nil, fmt.Errorf("geo_distance query requires a location field")
	}
	return &GeoDistanceQuery{Field: field, Distance: distance, Lat: lat, Lon: lon}, nil
}

func (q *GeoDistanceQuery) Type() string { return "geo_distance" }

func (q *GeoDistanceQuery) ToBluge() (bluge.Query, error) {
	km, err := parseDistanceKm(q.Distance)
	if err != nil {
		return nil, err
	}
	// Convert km to degrees: ~111 km per degree latitude.
	// Longitude degrees vary by cos(lat).
	latDelta := km / 111.0
	lonDelta := km / (111.0 * math.Cos(q.Lat*math.Pi/180.0))

	topLeftLon := q.Lon - lonDelta
	topLeftLat := q.Lat + latDelta
	bottomRightLon := q.Lon + lonDelta
	bottomRightLat := q.Lat - latDelta

	return bluge.NewGeoBoundingBoxQuery(topLeftLon, topLeftLat, bottomRightLon, bottomRightLat).SetField(q.Field), nil
}

// GeoBoundingBoxQuery matches documents within a geographic bounding box.
type GeoBoundingBoxQuery struct {
	Field         string
	TopLeftLat    float64
	TopLeftLon    float64
	BotRightLat   float64
	BotRightLon   float64
}

func parseGeoBoundingBoxQuery(body map[string]interface{}) (*GeoBoundingBoxQuery, error) {
	// Find the field (any key that is not a meta-key).
	field := ""
	var topLeftLat, topLeftLon, botRightLat, botRightLon float64
	for k, v := range body {
		field = k
		locMap, ok := v.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("geo_bounding_box field value must be an object")
		}
		tlRaw, ok := locMap["top_left"].(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("geo_bounding_box requires top_left object")
		}
		brRaw, ok := locMap["bottom_right"].(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("geo_bounding_box requires bottom_right object")
		}
		topLeftLat, _ = tlRaw["lat"].(float64)
		topLeftLon, _ = tlRaw["lon"].(float64)
		botRightLat, _ = brRaw["lat"].(float64)
		botRightLon, _ = brRaw["lon"].(float64)
		break
	}
	if field == "" {
		return nil, fmt.Errorf("geo_bounding_box query requires a field")
	}
	return &GeoBoundingBoxQuery{
		Field:       field,
		TopLeftLat:  topLeftLat,
		TopLeftLon:  topLeftLon,
		BotRightLat: botRightLat,
		BotRightLon: botRightLon,
	}, nil
}

func (q *GeoBoundingBoxQuery) Type() string { return "geo_bounding_box" }

func (q *GeoBoundingBoxQuery) ToBluge() (bluge.Query, error) {
	return bluge.NewGeoBoundingBoxQuery(q.TopLeftLon, q.TopLeftLat, q.BotRightLon, q.BotRightLat).SetField(q.Field), nil
}
