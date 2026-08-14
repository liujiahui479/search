package indexrecall

import (
	"git.in.zhihu.com/ad-engine/tower/maga/util/slices"
)

const Len2 = 2

func PaginateMapWithRet[K comparable, V any, R any](elements map[K]V, pageSize int, f func(map[K]V) []R) []R {
	ss := slices.PaginateMap(elements, pageSize)
	indexPage := len(ss)

	resultChan := make(chan []R, indexPage)
	for _, slice := range ss {
		go func(s map[K]V) {
			resultChan <- f(s)
		}(slice)
	}

	var finished int
	ret := make([]R, 0, len(elements)<<Len2)
	for {
		if r, ok := <-resultChan; ok {
			ret = append(ret, r...)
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

func PaginateWithIdx[T any, M any](e T, indexPage int, f func(int, T) M) []M {
	if indexPage <= 0 {
		return nil
	}

	resultChan := make(chan M, indexPage)
	for i := 0; i < indexPage; i++ {
		go func(idx int) {
			resultChan <- f(idx, e)
		}(i)
	}

	var finished int
	ret := make([]M, 0, indexPage)
	for {
		if m, ok := <-resultChan; ok {
			ret = append(ret, m)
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
