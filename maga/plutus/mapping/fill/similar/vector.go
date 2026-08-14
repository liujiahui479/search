package similar

import (
	"fmt"
	"math"

	"github.com/spf13/cast"
)

const (
	len2 = 2
)

func Cosine(a []float32, b []float32) float64 {
	var (
		aLen  = len(a)
		bLen  = len(b)
		s     float32
		sa    float64
		sb    float64
		count int
	)
	if aLen > bLen {
		count = aLen
	} else {
		count = bLen
	}
	for i := 0; i < count; i++ {
		if i >= bLen {
			sa += math.Pow(cast.ToFloat64(a[i]), len2)
			continue
		}
		if i >= aLen {
			sb += math.Pow(cast.ToFloat64(b[i]), len2)
			continue
		}
		s += a[i] * b[i]
		sa += math.Pow(cast.ToFloat64(a[i]), len2)
		sb += math.Pow(cast.ToFloat64(b[i]), len2)
	}
	return cast.ToFloat64(s) / (math.Sqrt(sa) * math.Sqrt(sb))
}

func CosineByDefIgnoreNormalize(v1, v2 []float32, defaultValue float64) (float64, error) {
	return CosineByDef(v1, v2, defaultValue, true)
}

func CosineByDef(v1, v2 []float32, defaultValue float64, isIgnoreNormalize bool) (float64, error) {
	if len(v1) != len(v2) {
		return 0, fmt.Errorf("vector dimensions are not equal, vec1: %d, vec2: %d", len(v1), len(v2))
	}
	if isZeroVector(v1) || isZeroVector(v2) {
		return defaultValue, nil
	}

	if !isIgnoreNormalize && !isNormalized(v1) {
		v1 = normalize(v1)
	}
	if !isIgnoreNormalize && !isNormalized(v2) {
		v2 = normalize(v2)
	}

	var sum float32
	for i := range v1 {
		sum += v1[i] * v2[i]
	}
	return float64(sum), nil
}

func normalize(vec []float32) []float32 {
	if isNormalized(vec) {
		return vec
	}

	normL2 := norm(vec)
	for i, v := range vec {
		vec[i] = v / normL2
	}
	return vec
}

func isZeroVector(vec []float32) bool {
	for _, v := range vec {
		if v != 0 {
			return false
		}
	}
	return true
}

func norm(vec []float32) float32 {
	var sum float32
	for _, v := range vec {
		sum += v * v
	}
	return float32(math.Sqrt(float64(sum)))
}

func isNormalized(vec []float32) bool {
	const tolerance = 1e-6
	return math.Abs(float64(norm(vec)-1)) < tolerance
}
