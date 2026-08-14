package tagconv

import (
	"strconv"

	"git.in.zhihu.com/one-rpc-go/grpc-tag-core/tag_core"
)

func MapWithScore(tagValues []*tag_core.TagValueInfo) map[string]float64 {
	if len(tagValues) == 0 {
		return nil
	}

	ret := make(map[string]float64, len(tagValues))
	for _, tagValue := range tagValues {
		if tagValue.TagMeta == nil {
			continue
		}
		ret[strconv.FormatUint(uint64(tagValue.TagMeta.MetaCode), 10)] = tagValue.TagMeta.Score
	}
	return ret
}
