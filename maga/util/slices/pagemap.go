package slices

func PaginateMap[K comparable, V any](elements map[K]V, pageSize int) []map[K]V {
	if len(elements) == 0 {
		return nil
	}

	pageIdx := len(elements)/pageSize + 1
	slices := make([]map[K]V, pageIdx)
	idx := 0
	for k, v := range elements {
		if m := slices[idx%pageIdx]; m == nil {
			slices[idx%pageIdx] = make(map[K]V, pageSize)
		}
		slices[idx%pageIdx][k] = v
		idx++
	}

	return slices
}
