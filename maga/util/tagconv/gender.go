package tagconv

import "git.in.zhihu.com/one-rpc-go/grpc-tag-core/tag_core"

const (
	GenderFemale  = 0
	GenderMale    = 1
	GenderUnknown = 2
)

func Gender(tagValues []*tag_core.TagValueInfo) int64 {
	if len(tagValues) == 0 {
		return GenderUnknown
	}

	switch tagValues[0].TagValue {
	case "Female":
		return GenderFemale
	case "Male":
		return GenderMale
	default:
		return GenderUnknown
	}
}
