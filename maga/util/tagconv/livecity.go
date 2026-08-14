package tagconv

import (
	"bufio"
	"bytes"
	_ "embed"
	"io"
	"strconv"
	"strings"

	"git.in.zhihu.com/one-rpc-go/grpc-tag-core/tag_core"
)

const (
	ProvienceLen = 3
	CityLen      = 4
)

type CitySDK struct {
	Citys     map[string]int64
	Provinces map[string]int64
}

//go:embed city_code.txt
var cityCodeData []byte

func NewCitySDK() *CitySDK {
	buff := bufio.NewReader(bytes.NewReader(cityCodeData))
	provinces := make(map[string]int64)
	citys := make(map[string]int64)
	for {
		data, _, eof := buff.ReadLine()
		if eof == io.EOF {
			break
		}
		arr := strings.Split(string(data), " ")
		switch len(arr) {
		case ProvienceLen:
			code, err := strconv.ParseInt(arr[0], 10, 64)
			if err == nil && code > 0 {
				provinces[arr[2]] = code
			}
		case CityLen:
			code, err := strconv.ParseInt(arr[0], 10, 64)
			if err == nil && code > 0 {
				citys[arr[3]] = code
			}
		default:
			continue
		}
	}

	return &CitySDK{
		Citys:     citys,
		Provinces: provinces,
	}
}

const LiveCityOverseas = 990000

func (cs *CitySDK) LiveCity(tagValues []*tag_core.TagValueInfo) int64 {
	if len(tagValues) == 0 {
		return LiveCityOverseas
	}

	tagValue := tagValues[0].TagValue
	if cityCode, ok := cs.Citys[tagValue]; ok && cityCode > 0 {
		return cityCode
	}

	if cityCode, ok := cs.Provinces[tagValue]; ok && cityCode > 0 {
		return cityCode
	}
	return LiveCityOverseas
}
