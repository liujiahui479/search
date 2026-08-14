package genericdb

import (
	"strconv"

	"google.golang.org/protobuf/proto"

	"git.in.zhihu.com/ad-engine/tower/maga/util/byteconv"
	"git.in.zhihu.com/ad-engine/tower/maga/util/json"
)

type keyGenerateFunc[T comparable] func(T) string

type parseFunc[T any] func([]byte) (T, error)

func ParseAsString(data []byte) (string, error) {
	return byteconv.BytesToString(data), nil
}

func ParseAsInt64(data []byte) (int64, error) {
	return strconv.ParseInt(string(data), 10, 64)
}

func ParseAsFloat64(data []byte) (float64, error) {
	return strconv.ParseFloat(string(data), 64)
}

func ParseAsJSON[T any](data []byte) (T, error) {
	var v T
	err := json.Unmarshal(data, &v)
	return v, err
}

func ParseAsProtocolBuffer[T proto.Message](data []byte) (T, error) {
	var v T
	err := proto.Unmarshal(data, v)
	return v, err
}

func ParseAsInt(data []byte) (int, error) {
	return strconv.Atoi(string(data))
}
