package vector

import "math"

// CosineSimilarity returns the cosine similarity between two vectors.
// Returns 0 if either vector is zero-length.
func CosineSimilarity(a, b []float32) float32 {
	if len(a) != len(b) || len(a) == 0 {
		return 0
	}
	var dot, normA, normB float64
	for i := range a {
		ai := float64(a[i])
		bi := float64(b[i])
		dot += ai * bi
		normA += ai * ai
		normB += bi * bi
	}
	if normA == 0 || normB == 0 {
		return 0
	}
	return float32(dot / (math.Sqrt(normA) * math.Sqrt(normB)))
}

// EuclideanDistance returns the Euclidean distance between two vectors.
func EuclideanDistance(a, b []float32) float32 {
	if len(a) != len(b) || len(a) == 0 {
		return 0
	}
	var sum float64
	for i := range a {
		d := float64(a[i]) - float64(b[i])
		sum += d * d
	}
	return float32(math.Sqrt(sum))
}

// DotProduct returns the dot product of two vectors.
func DotProduct(a, b []float32) float32 {
	if len(a) != len(b) || len(a) == 0 {
		return 0
	}
	var sum float64
	for i := range a {
		sum += float64(a[i]) * float64(b[i])
	}
	return float32(sum)
}

// Score computes a similarity score between a and b using the given metric.
// Supported metrics: "cosine" (default), "l2_norm" / "euclidean", "dot_product".
// For euclidean distance the score is inverted to 1/(1+dist) so higher is better.
func Score(a, b []float32, metric string) float32 {
	switch metric {
	case "l2_norm", "euclidean":
		dist := EuclideanDistance(a, b)
		return 1.0 / (1.0 + dist)
	case "dot_product":
		return DotProduct(a, b)
	default:
		// cosine (default)
		return CosineSimilarity(a, b)
	}
}
