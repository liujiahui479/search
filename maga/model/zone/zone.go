package zone

const (
	AdZoneAppletQuestionList    = 1008
	AdZoneAppletAnswerBottom    = 1009
	AdZoneAppletAnswerRecommend = 1010
	AdZoneAppletFeedRecommend   = 1011
)

const (
	AdZoneAppFeed               = 8
	AdZoneAppAnswerRecommend    = 20
	AdZoneAppLaunch             = 21
	AdZoneAppQuestionFeed       = 30
	AdZoneAppCommentsCard       = 31
	AdZoneAppSearchPage         = 33
	AdZoneAppAnswerNewBig       = 105
	AdZoneAppRewardVideo        = 106
	AdZoneAppRewardTask         = 107
	AdZoneAppRewardWelfare      = 108
	AdZoneAppRewardSelfWelfare  = 109
	AdZoneAppBlackVideo         = 314
	AdZoneAnswerContent         = 417
	AdZoneArticleContent        = 419
	AdZoneHotSearch             = 542
	AdZoneSearchMate            = 1317
	AdZoneArticleBottom         = 1620
	AdZoneShortContainerAnswer  = 1621
	AdZoneShortContainerArticle = 1622
	AdZoneAppFollowFeed         = 1650
	AdZoneFloatCorner           = 777
	AdZoneTopStoryBanner        = 24

	AdZoneWebHomeRectangle          = 1
	AdZoneWebHomeFollowRectangle    = 2
	AdZoneWebContentRectangle       = 3
	AdZoneWebContentFollowRectangle = 4
	AdZoneFeed                      = 7
	AdZoneWebQuestionFeed           = 236
	AdZoneWebArticleRight           = 6001
	AdZoneWebArticleSearch          = 6002
	AdZoneWebAnswerFeed             = 1628
	AdZoneWebArticleBottom          = 1629

	AdZoneZhiMengFeed  = 10005
	AdZoneZhiMengVideo = 2001

	AdZoneAttribution = 5311
	AdZoneNuwa        = 5209
	AdZoneMAU         = 5208

	AdZoneMobileQaAcross           = 14
	AdZoneMobileAnswerRecommend    = 19
	AdZoneMobileFirstPageRecommend = 197
	AdZoneMobileFirstPageLife      = 198
	AdZoneMobileFirstPageEducation = 199
	AdZoneMobileFirstPageAmuse     = 200
	AdZoneMobileFirstPageCar       = 201
	AdZoneMobileFirstPageFinance   = 202
	AdZoneMobileFirstPageWorkplace = 203
	AdZoneMobileFirstPageTech      = 204
	AdZoneMobileFirstPageSports    = 205
	AdZoneMobileAnswerLeaderBoard2 = 218
	AdZoneMobileAnswerCommend      = 219
	AdZoneMobileQABottom           = 1627
)

const (
	AdZoneBrand                   = 8998
	AdZoneTopstory                = 9999
	AdZoneAnswer                  = 8899
	AdZoneAd8                     = 8
	AdZoneAd30                    = 30
	AdZoneAd105                   = 105
	AdZoneSearch                  = 10001
	AdZoneQuestion                = 10002
	AdZoneRelatedRecommend        = 10003
	AdZoneArticle                 = 10004
	AdZoneZoca                    = 10005
	AdZoneVideo                   = 10006
	AdZoneBillboard3              = 1297
	AdZoneBillboard8              = 1298
	AdZoneBillboard20             = 1549
	AdZoneBillboard25             = 1550
	AdZoneSearchZoneF             = 10008
	AdZoneBillboardHot            = 10009
	AdZoneBillboardEveryoneSeeing = 10010
	AdZoneTopStoryPC              = 10012
	AdZoneTopStoryM               = 10013
	AdZoneFollow                  = 1650
)

func IsRewardZone(zoneID int64) bool {
	switch zoneID {
	case AdZoneAppRewardVideo, AdZoneAppRewardTask, AdZoneAppRewardWelfare, AdZoneAppRewardSelfWelfare:
		return true
	}
	return false
}

func IsPcSDKZone(zoneID int64) bool {
	switch zoneID {
	case AdZoneWebAnswerFeed, AdZoneWebArticleBottom, AdZoneWebArticleRight, AdZoneWebArticleSearch, AdZoneWebHomeRectangle, AdZoneWebHomeFollowRectangle, AdZoneWebContentRectangle, AdZoneWebContentFollowRectangle:
		return true
	}
	return false
}

func IsMSDKZone(zoneID int64) bool {
	switch zoneID {
	case AdZoneMobileQaAcross, AdZoneMobileAnswerRecommend, AdZoneMobileAnswerLeaderBoard2, AdZoneMobileAnswerCommend, AdZoneMobileQABottom:
		return true
	}
	return false
}
