package search

import (
	"fmt"

	"github.com/blugelabs/bluge"
	"github.com/blugelabs/bluge/numeric/geo"
)

// GeoPolygonQuery matches documents whose geo point falls inside a polygon.
type GeoPolygonQuery struct {
	Field  string
	Points []geo.Point
}

func parseGeoPolygonQuery(body map[string]interface{}) (*GeoPolygonQuery, error) {
	// Find the field (any key).
	for field, value := range body {
		locMap, ok := value.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("geo_polygon field value must be an object")
		}
		pointsRaw, ok := locMap["points"]
		if !ok {
			return nil, fmt.Errorf("geo_polygon requires a points array")
		}
		pointsArr, ok := pointsRaw.([]interface{})
		if !ok {
			return nil, fmt.Errorf("geo_polygon points must be an array")
		}
		points := make([]geo.Point, 0, len(pointsArr))
		for i, p := range pointsArr {
			pm, ok := p.(map[string]interface{})
			if !ok {
				return nil, fmt.Errorf("geo_polygon points[%d] must be an object with lat/lon", i)
			}
			lat, ok := pm["lat"].(float64)
			if !ok {
				return nil, fmt.Errorf("geo_polygon points[%d] requires numeric lat", i)
			}
			lon, ok := pm["lon"].(float64)
			if !ok {
				return nil, fmt.Errorf("geo_polygon points[%d] requires numeric lon", i)
			}
			points = append(points, geo.Point{Lon: lon, Lat: lat})
		}
		return &GeoPolygonQuery{Field: field, Points: points}, nil
	}
	return nil, fmt.Errorf("geo_polygon query requires a field")
}

func (q *GeoPolygonQuery) Type() string { return "geo_polygon" }

func (q *GeoPolygonQuery) ToBluge() (bluge.Query, error) {
	return bluge.NewGeoBoundingPolygonQuery(q.Points).SetField(q.Field), nil
}

// GeoShapeQuery matches documents whose geo shape intersects a given shape.
// Approximated with a bounding box for non-native shape support.
type GeoShapeQuery struct {
	Field         string
	ShapeType     string
	Coordinates   [][]float64
}

func parseGeoShapeQuery(body map[string]interface{}) (*GeoShapeQuery, error) {
	for field, value := range body {
		locMap, ok := value.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("geo_shape field value must be an object")
		}
		shapeRaw, ok := locMap["shape"]
		if !ok {
			return nil, fmt.Errorf("geo_shape requires a shape object")
		}
		shapeMap, ok := shapeRaw.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("geo_shape shape must be an object")
		}
		shapeType, _ := shapeMap["type"].(string)
		coordsRaw, ok := shapeMap["coordinates"]
		if !ok {
			return nil, fmt.Errorf("geo_shape shape requires coordinates")
		}
		coordsArr, ok := coordsRaw.([]interface{})
		if !ok {
			return nil, fmt.Errorf("geo_shape coordinates must be an array")
		}
		coords := make([][]float64, 0, len(coordsArr))
		for i, c := range coordsArr {
			cArr, ok := c.([]interface{})
			if !ok {
				return nil, fmt.Errorf("geo_shape coordinates[%d] must be an array", i)
			}
			pair := make([]float64, 0, len(cArr))
			for _, v := range cArr {
				f, ok := v.(float64)
				if !ok {
					return nil, fmt.Errorf("geo_shape coordinate value must be numeric")
				}
				pair = append(pair, f)
			}
			coords = append(coords, pair)
		}
		return &GeoShapeQuery{Field: field, ShapeType: shapeType, Coordinates: coords}, nil
	}
	return nil, fmt.Errorf("geo_shape query requires a field")
}

func (q *GeoShapeQuery) Type() string { return "geo_shape" }

func (q *GeoShapeQuery) ToBluge() (bluge.Query, error) {
	// Approximate all shape types with a bounding box derived from the coordinates.
	if len(q.Coordinates) < 2 {
		return bluge.NewMatchAllQuery(), nil
	}
	// For envelope type: coordinates are [[topLeftLon, topLeftLat], [bottomRightLon, bottomRightLat]].
	// For other types: compute bounding box.
	minLon, minLat := q.Coordinates[0][0], q.Coordinates[0][1]
	maxLon, maxLat := minLon, minLat
	for _, pt := range q.Coordinates {
		if len(pt) < 2 {
			continue
		}
		lon, lat := pt[0], pt[1]
		if lon < minLon {
			minLon = lon
		}
		if lon > maxLon {
			maxLon = lon
		}
		if lat < minLat {
			minLat = lat
		}
		if lat > maxLat {
			maxLat = lat
		}
	}
	// topLeft = (minLon, maxLat), bottomRight = (maxLon, minLat)
	return bluge.NewGeoBoundingBoxQuery(minLon, maxLat, maxLon, minLat).SetField(q.Field), nil
}
