package tagconv

import (
	"maps"

	"git.in.zhihu.com/one-rpc-go/grpc-tag-core/tag_core"
)

type TagUserProfile struct {
	Age                 int64
	Gender              int64
	Interests           map[string]float64
	Categories          map[string]float64
	LiveCity            int64
	FirstBayesInterests []*tag_core.TagValueInfo
}

func GetTagUserProfile(userID int64, ops *tag_core.ObjectProfiles, cs *CitySDK) *TagUserProfile {
	userProfile := &TagUserProfile{
		Gender:     GenderUnknown,
		Age:        AgeUnknown,
		LiveCity:   LiveCityOverseas,
		Interests:  make(map[string]float64),
		Categories: make(map[string]float64),
	}

	if userID == 0 {
		return userProfile
	}

	if ops == nil || len(ops.Profile) == 0 {
		return userProfile
	}

	for _, op := range ops.GetProfile() {
		if op == nil {
			continue
		}
		if op.ObjIdentity.Id == userID {
			parseUserProfile(op, userProfile, cs)
			break
		}
	}
	return userProfile
}

func parseUserProfile(op *tag_core.ObjectProfile, up *TagUserProfile, cs *CitySDK) {
	for tagName, tag := range op.Tags {
		if tag == nil {
			continue
		}
		if len(tag.TagItems) == 0 {
			continue
		}
		switch tagName {
		case AiUserAge:
			up.Age = Age(tag.TagItems[0].TagValueInfos)
		case AiUserGender:
			up.Gender = Gender(tag.TagItems[0].TagValueInfos)
		case TextBayesFirstRealtime, TextBayesFirstLongTerm, TextBayesFirstShortTerm:
			maps.Copy(up.Interests, Interests(InterestType_First, tag.TagItems[0].TagValueInfos))

			if tagName == TextBayesFirstRealtime {
				up.FirstBayesInterests = tag.TagItems[0].TagValueInfos
			}
		case TextBayesSecondRealtime, TextBayesSecondLongTerm, TextBayesSecondShortTerm:
			maps.Copy(up.Interests, Interests(InterestType_Second, tag.TagItems[0].TagValueInfos))
		case TextLongTermCategorySecond, TextRealtimeCategorySecond:
			maps.Copy(up.Categories, MapWithScore(tag.TagItems[0].TagValueInfos))
		case UserVisitCity:
			up.LiveCity = cs.LiveCity(tag.TagItems[0].TagValueInfos)
		default:

		}
	}
}
