package tagconv

import (
	"git.in.zhihu.com/one-rpc-go/grpc-tag-core/tag_core"
)

const (
	AgeLower18   int64 = 4
	Age18To24    int64 = 0
	Age24To30    int64 = 6
	Age30To40    int64 = 7
	AgeUpperTo40 int64 = 8
	AgeUnknown   int64 = 5
)

func Age(tagValues []*tag_core.TagValueInfo) int64 {
	if len(tagValues) == 0 {
		return AgeUnknown
	}

	switch tagValues[0].TagValue {
	case "Juvenile":
		return AgeLower18
	case "SmallYoungster":
		return Age18To24
	case "BigYoungster":
		return Age24To30
	case "MiddleYoungster":
		return Age30To40
	case "MiddleAge":
		return AgeUpperTo40
	default:
		return AgeUnknown
	}
}
