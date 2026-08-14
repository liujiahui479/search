package creativedb

const (
	TemplateCardAppFeedWord                   = "card_app_feed_word"
	TemplateCardAppFeed                       = "card_app_feed"
	TemplateAnswerRecommendAppCardMultiImages = "answer_recommend_app_card_multi_images"
	TemplateAnswerRecommendAppCardSmallImage  = "answer_recommend_app_card_small_image"
	TemplateCardAppFeedVideo                  = "video_app_feed"
	TemplateWindowAppFeed                     = "window_app_feed"
	TemplateLaunchImage                       = "image_app_launch"
	TemplateLaunchGif                         = "gif_app_launch"
	TemplateLaunchVideo                       = "video_app_launch"
	TemplateVirtualDoubleImg                  = "virtual_double_img"
	TemplateAnswerSmallImage                  = "answer_small_image_plutus"
	TemplateLaunchCommissionImage             = "commission_image_app_launch"
	TemplateHaveLive                          = "app_topstory_have_live"
	TemplateNoLive                            = "app_topstory_no_live"
	TemplateLaunchImageMulti                  = "image_app_launch_multi_plutus"
	TemplateLaunchFullImageMulti              = "full_screen_image_app_launch_multi_plutus"
	TemplateLaunchVideoMulti5s                = "video_app_launch_multi_5s_plutus"
	TemplateLaunchFullVideoMulti5s            = "full_screen_video_app_launch_multi_5s_plutus"
	TemplateZMBigImage                        = "big_image_plutus_zm"
	TemplateBigImage                          = "big_image_plutus"
	TemplateFeedWebCard                       = "card_web_feed"
	TemplateWebImageBanner                    = "web_image_banner"
	TemplateWebImageFeed                      = "web_image_feed"
	TemplateWebWordFeed                       = "web_word"
	TemplateHomePageRecommend                 = "app_feed_recommend"
	TemplateVideoPlutus                       = "video_plutus"
	TemplateAppLaunchZhihuVideo               = "video_app_launch"
	TemplateWord                              = "app_feed_word"
	TemplateNonStandard                       = "non_standard"
	TemplateVerticalImage                     = "small_vertical_image"
	TemplateVerticalVideo                     = "video_vertical_app_feed"
	TemplateVerticalImageV2                   = "small_vertical_image_34"
	TemplateVerticalVideoV2                   = "video_vertical_app_feed_34"
)

const (
	TemplateIDBigImagePlutus      = 11
	TemplateIDMultiImagesPlutus   = 15
	TemplateIDVideoPlutus         = 17
	TemplateIDSmallImagePlutus    = 13
	TemplateIDAppFeedWord         = 48
	TemplateIDAppTopstoryHaveLive = 116
	TemplateIDAppTopstoryNoLive   = 117
)

func IsMultiLaunch(templateName string) bool {
	switch templateName {
	case TemplateLaunchImageMulti,
		TemplateLaunchFullImageMulti,
		TemplateLaunchVideoMulti5s,
		TemplateLaunchFullVideoMulti5s:
		return true
	}
	return false
}

func IsVideoMultiTemplate(templateName string) bool {
	switch templateName {
	case TemplateLaunchVideoMulti5s,
		TemplateLaunchFullVideoMulti5s:
		return true
	}
	return false
}

func IsFullScreenLaunch(templateName string) bool {
	switch templateName {
	case TemplateLaunchFullVideoMulti5s,
		TemplateLaunchFullImageMulti:
		return true
	}
	return false
}

func IsVideoLaunch(templateName string) bool {
	switch templateName {
	case TemplateCardAppFeedVideo,
		TemplateAppLaunchZhihuVideo,
		TemplateLaunchVideoMulti5s,
		TemplateVerticalVideo,
		TemplateVerticalVideoV2,
		TemplateLaunchFullVideoMulti5s:
		return true
	}
	return false
}

const (
	AdVerbArticle    = "PROMOTE_ARTICLE"
	AdVerbQuestion   = "PROMOTE_QUESTION"
	AdVerbMember     = "PROMOTE_MEMBER"
	AdVerbURLCard    = "PROMOTE_URL_CARD"
	AdVerbImage      = "PROMOTE_IMAGE"
	AdVerbWord       = "PROMOTE_WORD"
	AdVerbVideo      = "PROMOTE_VIDEO_CARD"
	AdVerbPage       = "PROMOTE_PROMOTION_PAGE"
	AdVerbSmallImage = "PROMOTE_SMALL_IMAGE_CARD"
	AdVerbMultuImage = "PROMOTE_MULTI_IMAGES_CARD"
	AdVerbWindow     = "PROMOTE_WINDOW_CARD"
)

//nolint:gochecknoglobals
var templateAdVerbMap = map[string]string{

	"image_web_feed":    AdVerbImage,
	"article_web_feed":  AdVerbArticle,
	"question_web_feed": AdVerbQuestion,
	"account_web_feed":  AdVerbMember,
	TemplateFeedWebCard: AdVerbURLCard,

	"article_app_feed":       AdVerbArticle,
	"question_app_feed":      AdVerbQuestion,
	"account_app_feed":       AdVerbMember,
	TemplateCardAppFeed:      AdVerbURLCard,
	TemplateCardAppFeedWord:  AdVerbWord,
	TemplateCardAppFeedVideo: AdVerbVideo,
	TemplateHaveLive:         AdVerbURLCard,
	TemplateNoLive:           AdVerbURLCard,
	TemplateVerticalImage:    AdVerbArticle,
	TemplateVerticalVideo:    AdVerbVideo,
	TemplateVerticalImageV2:  AdVerbArticle,
	TemplateVerticalVideoV2:  AdVerbVideo,

	"question_app_qa":  AdVerbQuestion,
	"article_app_qa":   AdVerbArticle,
	"account_app_qa":   AdVerbMember,
	"promotion_app_qa": AdVerbPage,
	"url_app_qa":       AdVerbURLCard,

	TemplateAnswerRecommendAppCardSmallImage:  AdVerbSmallImage,
	TemplateAnswerRecommendAppCardMultiImages: AdVerbMultuImage,
	TemplateWindowAppFeed:                     AdVerbWindow,
	TemplateLaunchImage:                       "",
	TemplateLaunchGif:                         "",
	TemplateLaunchVideo:                       "",
	TemplateWebImageBanner:                    "",
	TemplateWebImageFeed:                      AdVerbURLCard,
}

func GetAdVerbFromTemplate(template string) string {
	return templateAdVerbMap[template]
}

func NewTemplateIsVideo(newTemplateName string) bool {
	switch newTemplateName {
	case TemplateLaunchVideo,
		TemplateLaunchVideoMulti5s,
		TemplateLaunchFullVideoMulti5s,
		TemplateVideoPlutus:
		return true
	}
	return false
}

func NewTemplateIsImage(newTemplateName string) bool {
	switch newTemplateName {
	case TemplateAnswerRecommendAppCardMultiImages,
		TemplateAnswerRecommendAppCardSmallImage,
		TemplateLaunchImage,
		TemplateAnswerSmallImage,
		TemplateLaunchCommissionImage,
		TemplateLaunchImageMulti,
		TemplateLaunchFullImageMulti,
		TemplateZMBigImage,
		TemplateBigImage,
		TemplateWebImageBanner,
		TemplateWebImageFeed,
		TemplateVerticalImage,
		TemplateVerticalImageV2:
		return true
	}
	return false
}

func NewTemplateIsWord(newTemplateName string) bool {
	switch newTemplateName {
	case TemplateCardAppFeedWord,
		TemplateWord,
		TemplateWebWordFeed:
		return true
	}
	return false
}

func NewTemplateIsGif(newTemplateName string) bool {
	switch newTemplateName {
	case TemplateLaunchGif:
		return true
	}
	return false
}

func NewTemplateIsLive(newTemplateName string) bool {
	switch newTemplateName {
	case TemplateHaveLive,
		TemplateNoLive:
		return true
	}
	return false
}
