package zone

import (
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
)

const (
	AdSignShow    = 0
	AdSignHide    = 1
	AdSignAdStory = 2
)

func IsNoVideoWatchNumZone(zoneID int64) bool {
	switch zoneID {
	case modelZone.AdZoneShortContainerAnswer, modelZone.AdZoneShortContainerArticle:
		return true
	default:
		return false
	}
}

func IsAppAdjsonZone(zoneID int64) bool {
	switch zoneID {
	case modelZone.AdZoneAppFeed,
		modelZone.AdZoneAppAnswerRecommend,
		modelZone.AdZoneAppLaunch,
		modelZone.AdZoneAppQuestionFeed,
		modelZone.AdZoneAppCommentsCard,
		modelZone.AdZoneAppSearchPage,
		modelZone.AdZoneAppAnswerNewBig,
		modelZone.AdZoneAnswerContent,
		modelZone.AdZoneArticleContent:
		return true
	default:
		return false
	}
}

func IsMustAdjsonZone(zoneID int64) bool {
	switch zoneID {

	case modelZone.AdZoneWebHomeRectangle,
		modelZone.AdZoneWebHomeFollowRectangle,
		modelZone.AdZoneWebContentRectangle,
		modelZone.AdZoneWebContentFollowRectangle,
		modelZone.AdZoneFeed,
		modelZone.AdZoneWebArticleRight,
		modelZone.AdZoneWebArticleSearch,
		modelZone.AdZoneWebQuestionFeed:
		return true

	case modelZone.AdZoneMobileQaAcross,
		modelZone.AdZoneMobileAnswerRecommend,
		modelZone.AdZoneMobileFirstPageRecommend,
		modelZone.AdZoneMobileFirstPageLife,
		modelZone.AdZoneMobileFirstPageEducation,
		modelZone.AdZoneMobileFirstPageAmuse,
		modelZone.AdZoneMobileFirstPageCar,
		modelZone.AdZoneMobileFirstPageFinance,
		modelZone.AdZoneMobileFirstPageWorkplace,
		modelZone.AdZoneMobileFirstPageTech,
		modelZone.AdZoneMobileFirstPageSports,
		modelZone.AdZoneMobileAnswerLeaderBoard2,
		modelZone.AdZoneMobileQABottom,
		modelZone.AdZoneMobileAnswerCommend:
		return true

	case modelZone.AdZoneAppBlackVideo,
		modelZone.AdZoneSearchMate,
		modelZone.AdZoneArticleBottom,
		modelZone.AdZoneShortContainerAnswer,
		modelZone.AdZoneShortContainerArticle:
		return true

	case modelZone.AdZoneZhiMengFeed, modelZone.AdZoneZhiMengVideo:
		return true

	default:
		return false
	}
}

func IsWebStyleZoneIDs(zoneID int64) bool {
	switch zoneID {
	case modelZone.AdZoneWebHomeRectangle,
		modelZone.AdZoneWebHomeFollowRectangle,
		modelZone.AdZoneWebContentRectangle,
		modelZone.AdZoneWebContentFollowRectangle,
		modelZone.AdZoneWebArticleRight,
		modelZone.AdZoneWebArticleSearch,
		modelZone.AdZoneWebAnswerFeed,
		modelZone.AdZoneWebArticleBottom:
		return true
	default:
		return false
	}
}

func IsNoneStyleCanAdJSONZoneIDs(zoneID int64) bool {
	switch zoneID {
	case modelZone.AdZoneAppLaunch,
		modelZone.AdZoneWebHomeRectangle,
		modelZone.AdZoneWebHomeFollowRectangle,
		modelZone.AdZoneWebContentRectangle,
		modelZone.AdZoneWebContentFollowRectangle,
		modelZone.AdZoneWebQuestionFeed,
		modelZone.AdZoneSearchMate,
		modelZone.AdZoneZhiMengFeed,
		modelZone.AdZoneZhiMengVideo,
		modelZone.AdZoneAppSearchPage,
		modelZone.AdZoneWebArticleRight,
		modelZone.AdZoneWebArticleSearch,
		modelZone.AdZoneAppRewardSelfWelfare,
		modelZone.AdZoneFloatCorner,
		modelZone.AdZoneWebArticleBottom,
		modelZone.AdZoneWebAnswerFeed:
		return true

	default:
		return false
	}
}

func IsAppFrontEndZone(zoneID int64) bool {
	switch zoneID {
	case modelZone.AdZoneAppAnswerRecommend,
		modelZone.AdZoneAppAnswerNewBig,
		modelZone.AdZoneAppSearchPage,
		modelZone.AdZoneArticleBottom:
		return true
	default:
		return false
	}
}

func IsNoneVersionCanAdJSONZoneIDs(zoneID int64) bool {
	switch zoneID {
	case modelZone.AdZoneZhiMengFeed, modelZone.AdZoneZhiMengVideo:
		return true
	default:
		return false
	}
}

func IsFrontEndStyleZoneIDs(zoneID int64) bool {
	switch zoneID {
	case modelZone.AdZoneFeed,
		modelZone.AdZoneAppAnswerNewBig,
		modelZone.AdZoneAppAnswerRecommend,
		modelZone.AdZoneAppSearchPage,
		modelZone.AdZoneAnswerContent,
		modelZone.AdZoneArticleContent,
		modelZone.AdZoneArticleBottom,
		modelZone.AdZoneHotSearch:
		return true
	case
		modelZone.AdZoneMobileQaAcross,
		modelZone.AdZoneMobileAnswerRecommend,
		modelZone.AdZoneMobileFirstPageRecommend,
		modelZone.AdZoneMobileFirstPageLife,
		modelZone.AdZoneMobileFirstPageEducation,
		modelZone.AdZoneMobileFirstPageAmuse,
		modelZone.AdZoneMobileFirstPageCar,
		modelZone.AdZoneMobileFirstPageFinance,
		modelZone.AdZoneMobileFirstPageWorkplace,
		modelZone.AdZoneMobileFirstPageTech,
		modelZone.AdZoneMobileFirstPageSports,
		modelZone.AdZoneMobileAnswerLeaderBoard2,
		modelZone.AdZoneMobileQABottom,
		modelZone.AdZoneMobileAnswerCommend:
		return true
	case
		modelZone.AdZoneAppletQuestionList,
		modelZone.AdZoneAppletAnswerBottom,
		modelZone.AdZoneAppletAnswerRecommend,
		modelZone.AdZoneAppCommentsCard,
		modelZone.AdZoneAppletFeedRecommend:
		return true
	default:
		return false
	}
}

func IsAppStyleZone(zoneID int64) bool {
	switch zoneID {
	case modelZone.AdZoneAppFeed,
		modelZone.AdZoneAppQuestionFeed,
		modelZone.AdZoneAppBlackVideo,
		modelZone.AdZoneShortContainerAnswer,
		modelZone.AdZoneShortContainerArticle:
		return true
	default:
		return false
	}
}

func IsAdSignZone(zoneID int64) bool {
	switch zoneID {
	case modelZone.AdZoneAppAnswerRecommend,
		modelZone.AdZoneAppQuestionFeed,
		modelZone.AdZoneAppCommentsCard,
		modelZone.AdZoneAppSearchPage:
		return true
	default:
		return false
	}
}

func IsShortContainerZone(id int64) bool {
	switch id {
	case modelZone.AdZoneShortContainerAnswer,
		modelZone.AdZoneShortContainerArticle:
		return true
	default:
		return false
	}
}

func IsPcWebZone(zoneID int64) bool {
	switch zoneID {
	case modelZone.AdZoneWebHomeRectangle,
		modelZone.AdZoneWebHomeFollowRectangle,
		modelZone.AdZoneWebContentRectangle,
		modelZone.AdZoneWebContentFollowRectangle,
		modelZone.AdZoneFeed,
		modelZone.AdZoneWebArticleRight,
		modelZone.AdZoneWebArticleSearch,
		modelZone.AdZoneWebQuestionFeed:
		return true
	default:
		return false
	}
}

func IsZhiMengZone(zoneID int64) bool {
	switch zoneID {
	case modelZone.AdZoneZhiMengFeed, modelZone.AdZoneZhiMengVideo:
		return true
	default:
		return false
	}
}

func IsSpecialZone(zoneID int64) bool {
	switch zoneID {
	case modelZone.AdZoneZhiMengFeed, modelZone.AdZoneZhiMengVideo, modelZone.AdZoneNuwa, modelZone.AdZoneMAU, modelZone.AdZoneAttribution:
		return true
	default:
		return false
	}
}

func IsAdBottomNewPath(zoneID int64, nativeSign string) bool {
	return IsAdBottomZone(zoneID) && nativeSign == "1"
}

func IsAdBottomZone(zoneID int64) bool {
	switch zoneID {
	case modelZone.AdZoneAppAnswerNewBig,
		modelZone.AdZoneArticleBottom:
		return true
	default:
		return false
	}
}

func IsNoneCanvasVersionZoneIDs(zoneID int64) bool {
	return IsZhiMengZone(zoneID)
}

func IsNuwaFamily(id int64) bool {
	switch id {
	case modelZone.AdZoneNuwa, modelZone.AdZoneMAU:
		return true
	default:
		return false
	}
}

func IsNegFeedbackZones(id int64) bool {
	switch id {
	case modelZone.AdZoneAppFeed, modelZone.AdZoneShortContainerAnswer, modelZone.AdZoneShortContainerArticle:
		return true
	case modelZone.AdZoneWebHomeRectangle, modelZone.AdZoneWebHomeFollowRectangle, modelZone.AdZoneWebContentRectangle, modelZone.AdZoneWebContentFollowRectangle, modelZone.AdZoneFeed, modelZone.AdZoneWebArticleRight, modelZone.AdZoneWebQuestionFeed, modelZone.AdZoneWebAnswerFeed, modelZone.AdZoneWebArticleBottom:
		return true
	default:
		return false
	}
}

func IsProductCloseZones(id int64) bool {
	if IsNuwaFamily(id) {
		return false
	}
	if IsNegFeedbackZones(id) {
		return false
	}
	switch id {
	case modelZone.AdZoneAppLaunch, modelZone.AdZoneSearchMate:
		return false
	default:
		return true
	}
}

func IsTopicZone(id int64) bool {
	switch id {
	case modelZone.AdZoneAppAnswerNewBig, modelZone.AdZoneArticleBottom, modelZone.AdZoneShortContainerArticle, modelZone.AdZoneFloatCorner, modelZone.AdZoneShortContainerAnswer, modelZone.AdZoneAppQuestionFeed:
		return true
	default:
		return false
	}
}

func ExcludeZone(zoneID int64) bool {
	return zoneID == modelZone.AdZoneAppQuestionFeed || zoneID == modelZone.AdZoneAppAnswerNewBig
}

var queryZone = map[int64]struct{}{
	modelZone.AdZoneAppAnswerRecommend: {},
	modelZone.AdZoneAppQuestionFeed:    {},
	modelZone.AdZoneAppCommentsCard:    {},
	modelZone.AdZoneAppAnswerNewBig:    {},
}

func IsQueryZoneID(id int64) bool {
	_, ok := queryZone[id]
	return ok
}

func IsCarouselZoneID(zoneID int64) bool {
	switch zoneID {
	case modelZone.AdZoneAppAnswerNewBig,
		modelZone.AdZoneAppQuestionFeed,
		modelZone.AdZoneArticleBottom,
		modelZone.AdZoneShortContainerAnswer,
		modelZone.AdZoneShortContainerArticle:
		return true
	}
	return false
}

func IsMIconZone(zoneID int64) bool {
	switch zoneID {
	case modelZone.AdZoneMobileQaAcross, modelZone.AdZoneMobileAnswerLeaderBoard2, modelZone.AdZoneMobileQABottom:
		return true
	}
	return false
}
