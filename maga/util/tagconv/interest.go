package tagconv

import (
	"fmt"

	"git.in.zhihu.com/one-rpc-go/grpc-tag-core/tag_core"
)

type InterestType int64

//nolint:stylecheck
const (
	InterestType_First  InterestType = 1
	InterestType_Second InterestType = 2
)

func Interests(it InterestType, tagValues []*tag_core.TagValueInfo) map[string]float64 {
	if len(tagValues) == 0 {
		return nil
	}

	ret := make(map[string]float64, len(tagValues))
	for _, tagValue := range tagValues {
		if tagValue.TagMeta == nil {
			continue
		}
		key := fmt.Sprintf("%d_%d", it, tagValue.TagMeta.MetaCode)
		ret[key] = tagValue.TagMeta.Score
	}
	return ret
}
