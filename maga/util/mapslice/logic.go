package mapslice

func ContainsOne[K comparable, V any](m map[K]V, s []K) bool {
	for _, v := range s {
		if _, ok := m[v]; ok {
			return true
		}
	}
	return false
}

func Intersect[K comparable, V any](m map[K]V, s []K) []K {
	capacity := min(len(m), len(s))

	if capacity == 0 {
		return nil
	}

	result := make([]K, 0, capacity)

	for _, v := range s {
		if _, ok := m[v]; ok {
			result = append(result, v)
		}
	}

	return result
}
