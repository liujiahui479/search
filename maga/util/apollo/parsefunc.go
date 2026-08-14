package apollo

import (
	"strconv"

	"git.in.zhihu.com/ad-engine/tower/maga/util/byteconv"
	"git.in.zhihu.com/ad-engine/tower/maga/util/json"
)

type parseFunc[T any] func(string) (T, error)

func ParseAsJSON[T any](value string) (v T, err error) {
	err = json.Unmarshal(byteconv.StringToBytes(value), &v)
	return v, err
}

func ParseAsFloat64(value string) (v float64, err error) {
	return strconv.ParseFloat(value, 64)
}

func ParseAsInt(value string) (int, error) {
	return strconv.Atoi(value)
}

func ParseAsMapStringFloat64(value string) (map[string]float64, error) {
	m := make(map[string]float64)
	err := json.Unmarshal(byteconv.StringToBytes(value), &m)
	return m, err
}
