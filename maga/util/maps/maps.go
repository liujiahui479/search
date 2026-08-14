package maps

func Merge[K comparable, V any](maps ...map[K]V) map[K]V {
	if len(maps) == 0 {
		return nil
	}

	if len(maps) == 1 {
		return maps[0]
	}

	total := 0
	for _, m := range maps {
		total += len(m)
	}

	result := make(map[K]V, total)
	for _, m := range maps {
		for k, v := range m {
			result[k] = v
		}
	}

	return result
}
