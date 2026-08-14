package slices

import (
	"math"
	"sync"
)

func Paginate[T any](elements []T, pageSize int) [][]T {
	total := len(elements)

	pages := int(math.Ceil(float64(total) / float64(pageSize)))

	slices := make([][]T, 0, pages)
	for i := 0; i < pages; i++ {
		start := i * pageSize
		end := start + pageSize
		if end > total {
			end = total
		}

		slices = append(slices, elements[start:end])
	}

	return slices
}

func PaginateWithRet[T any, M any](elements []T, pageSize int, f func([]T) []M) []M {
	if len(elements) <= pageSize {
		return f(elements)
	}

	slices := Paginate(elements, pageSize)
	indexPage := len(slices)

	resultChan := make(chan []M, indexPage)
	for _, slice := range slices {
		go func(s []T) {
			resultChan <- f(s)
		}(slice)
	}

	var finished int
	ret := make([]M, 0, len(elements))
	for {
		if m, ok := <-resultChan; ok {
			ret = append(ret, m...)
			finished++
		}

		if finished == indexPage {
			break
		}
	}

	if finished == indexPage {
		close(resultChan)
	}
	return ret
}

func PaginateWithoutRet[T any](elements []T, pageSize int, f func([]T)) {
	slices := Paginate(elements, pageSize)
	var wg sync.WaitGroup
	wg.Add(len(slices))
	for _, slice := range slices {
		go func(slice []T) {
			defer wg.Done()
			f(slice)
		}(slice)
	}
	wg.Wait()
}
