package typeconv

func SliceToMap[T comparable](sli []T) map[T]struct{} {
	m := make(map[T]struct{}, len(sli))
	for _, v := range sli {
		m[v] = struct{}{}
	}
	return m
}

func MapToSlices[T comparable](m map[T]struct{}) []T {
	sli := make([]T, 0, len(m))
	for k := range m {
		sli = append(sli, k)
	}
	return sli
}
