package appversion

import (
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/creativedb"
	"git.in.zhihu.com/ad-engine/tower/maga/util/version"
)

const (
	style10      = "9.34"
	StyleAfter10 = "10.1.0"
)

const (
	AppFlavorGooglePlay = "play"
)

const (
	VersionWordAndroid               = "5.1"
	VersionWordIOS                   = "4.0"
	VersionMultiImageAndroid         = "5.7"
	VersionMultiImageIOS             = "4.6"
	VersionTopstorySmallImageAndroid = "5.10"
	VersionTopstorySmallImageIOS     = "4.9"
	VersionVideoAndroid              = "5.15"
	VersionVideoIOS                  = "4.14"
	Version105VideoAndroid           = "5.21"
	Version105VideoIOS               = "4.20"
	Version1620VideoAndroid          = "5.21"
	Version1620VideoIOS              = "4.20"
	VersionWindowAndroid             = "5.25"
	VersionWindowIOS                 = "4.24"
	Version21ImageAndroid            = "4.56"
	Version21GifAndroid              = "4.56"
	Version21VideoAndroid            = "5.3"
	Version21ImageIOS                = "4.24"
	Version21GifIOS                  = "4.24"
	Version21VideoIOS                = "4.24"
	VersionOrgAndroid                = "5.27"
	VersionOrgIOS                    = "4.26"
	VersionGooglePlay                = "6.2"
	Version21NewImageAndroid         = "6.8"
	Version21NewImageIos             = "6.8"
	VersionNativeTargetAndroid       = "6.11"
	VersionNativeTargetIos           = "6.10"
	VersionCtripIOS                  = "5.0"
	VersionCtripIOS2                 = "6.1.0"
	VersionQudianIOS                 = "6.23"
	VersionQudianAndroid             = "6.26"
	Version8Live                     = "6.36"
	Version21ImageMulti              = "6.37"
	VersionShortContainer            = "8.49"
	Version33Download                = "9.19"
	VersionPlayClickVersion          = "6.38"
	VersionFullScreenVersion         = "6.65.0"
	VersionVideoComponentVersion     = "7.7.0"
	VersionVertical                  = "10.66.0"
)

type AppVersion struct {
	versionAndroid map[int64]map[string]string
	versionIOS     map[int64]map[string]string
}

func NewAppVersion() *AppVersion {
	versionAndroid := make(map[int64]map[string]string)
	versionIOS := make(map[int64]map[string]string)

	versionAndroid[modelZone.AdZoneAppFeed] = map[string]string{
		creativedb.TemplateCardAppFeedWord:                   VersionWordAndroid,
		creativedb.TemplateAnswerRecommendAppCardSmallImage:  VersionTopstorySmallImageAndroid,
		creativedb.TemplateAnswerRecommendAppCardMultiImages: VersionMultiImageAndroid,
		creativedb.TemplateCardAppFeedVideo:                  VersionVideoAndroid,
		creativedb.TemplateWindowAppFeed:                     VersionWindowAndroid,
		creativedb.TemplateHaveLive:                          Version8Live,
		creativedb.TemplateNoLive:                            Version8Live,
		creativedb.TargetTypeNative:                          VersionNativeTargetAndroid,
		creativedb.TemplateVerticalVideo:                     VersionVertical,
		creativedb.TemplateVerticalImage:                     VersionVertical,
		creativedb.TemplateVerticalVideoV2:                   VersionVertical,
		creativedb.TemplateVerticalImageV2:                   VersionVertical,
	}

	versionIOS[modelZone.AdZoneAppFeed] = map[string]string{
		creativedb.TemplateCardAppFeedWord:                   VersionWordIOS,
		creativedb.TemplateAnswerRecommendAppCardSmallImage:  VersionTopstorySmallImageIOS,
		creativedb.TemplateAnswerRecommendAppCardMultiImages: VersionMultiImageIOS,
		creativedb.TemplateCardAppFeedVideo:                  VersionVideoIOS,
		creativedb.TemplateWindowAppFeed:                     VersionWindowIOS,
		creativedb.TemplateHaveLive:                          Version8Live,
		creativedb.TemplateNoLive:                            Version8Live,
		creativedb.TargetTypeNative:                          VersionNativeTargetIos,
		creativedb.TemplateVerticalVideo:                     VersionVertical,
		creativedb.TemplateVerticalImage:                     VersionVertical,
		creativedb.TemplateVerticalVideoV2:                   VersionVertical,
		creativedb.TemplateVerticalImageV2:                   VersionVertical,
	}

	versionAndroid[modelZone.AdZoneAppAnswerRecommend] = map[string]string{
		creativedb.TemplateCardAppFeedWord: VersionWordAndroid,
	}
	versionIOS[modelZone.AdZoneAppAnswerRecommend] = map[string]string{
		creativedb.TemplateCardAppFeedWord: VersionWordIOS,
	}

	versionAndroid[modelZone.AdZoneAppLaunch] = map[string]string{
		creativedb.TemplateLaunchImage:            Version21ImageAndroid,
		creativedb.TemplateLaunchGif:              Version21GifAndroid,
		creativedb.TemplateLaunchVideo:            Version21VideoAndroid,
		creativedb.TemplateLaunchCommissionImage:  Version21NewImageAndroid,
		creativedb.TemplateLaunchImageMulti:       Version21NewImageAndroid,
		creativedb.TemplateLaunchFullImageMulti:   Version21ImageMulti,
		creativedb.TemplateLaunchVideoMulti5s:     Version21VideoAndroid,
		creativedb.TemplateLaunchFullVideoMulti5s: Version21VideoAndroid,
	}

	versionIOS[modelZone.AdZoneAppLaunch] = map[string]string{
		creativedb.TemplateLaunchImage:            Version21ImageIOS,
		creativedb.TemplateLaunchGif:              Version21GifIOS,
		creativedb.TemplateLaunchVideo:            Version21VideoIOS,
		creativedb.TemplateLaunchCommissionImage:  Version21NewImageIos,
		creativedb.TemplateLaunchImageMulti:       Version21NewImageIos,
		creativedb.TemplateLaunchFullImageMulti:   Version21ImageMulti,
		creativedb.TemplateLaunchVideoMulti5s:     Version21VideoIOS,
		creativedb.TemplateLaunchFullVideoMulti5s: Version21VideoIOS,
	}

	versionAndroid[modelZone.AdZoneAppQuestionFeed] = map[string]string{
		creativedb.TemplateCardAppFeedWord:                   VersionWordAndroid,
		creativedb.TemplateAnswerRecommendAppCardMultiImages: VersionMultiImageAndroid,
		creativedb.TemplateCardAppFeedVideo:                  VersionVideoAndroid,
		creativedb.TargetTypeArticle:                         VersionOrgAndroid,
		creativedb.TemplateVerticalVideo:                     VersionVertical,
		creativedb.TemplateVerticalImage:                     VersionVertical,
		creativedb.TemplateVerticalVideoV2:                   VersionVertical,
		creativedb.TemplateVerticalImageV2:                   VersionVertical,
	}

	versionIOS[modelZone.AdZoneAppQuestionFeed] = map[string]string{
		creativedb.TemplateCardAppFeedWord:                   VersionWordIOS,
		creativedb.TemplateAnswerRecommendAppCardMultiImages: VersionMultiImageIOS,
		creativedb.TemplateCardAppFeedVideo:                  VersionVideoIOS,
		creativedb.TargetTypeArticle:                         VersionOrgIOS,
		creativedb.TemplateVerticalVideo:                     VersionVertical,
		creativedb.TemplateVerticalImage:                     VersionVertical,
		creativedb.TemplateVerticalVideoV2:                   VersionVertical,
		creativedb.TemplateVerticalImageV2:                   VersionVertical,
	}

	versionAndroid[modelZone.AdZoneAppAnswerNewBig] = map[string]string{
		creativedb.TemplateCardAppFeedVideo: Version105VideoAndroid,
		creativedb.TemplateVerticalVideo:    VersionVertical,
		creativedb.TemplateVerticalImage:    VersionVertical,
		creativedb.TemplateVerticalVideoV2:  VersionVertical,
		creativedb.TemplateVerticalImageV2:  VersionVertical,
	}

	versionIOS[modelZone.AdZoneAppAnswerNewBig] = map[string]string{
		creativedb.TemplateCardAppFeedVideo: Version105VideoIOS,
		creativedb.TemplateVerticalVideo:    VersionVertical,
		creativedb.TemplateVerticalImage:    VersionVertical,
		creativedb.TemplateVerticalVideoV2:  VersionVertical,
		creativedb.TemplateVerticalImageV2:  VersionVertical,
	}

	versionAndroid[modelZone.AdZoneArticleBottom] = map[string]string{
		creativedb.TemplateCardAppFeedVideo: Version1620VideoAndroid,
		creativedb.TemplateVerticalVideo:    VersionVertical,
		creativedb.TemplateVerticalImage:    VersionVertical,
		creativedb.TemplateVerticalVideoV2:  VersionVertical,
		creativedb.TemplateVerticalImageV2:  VersionVertical,
	}
	versionIOS[modelZone.AdZoneArticleBottom] = map[string]string{
		creativedb.TemplateCardAppFeedVideo: Version1620VideoIOS,
		creativedb.TemplateVerticalVideo:    VersionVertical,
		creativedb.TemplateVerticalImage:    VersionVertical,
		creativedb.TemplateVerticalVideoV2:  VersionVertical,
		creativedb.TemplateVerticalImageV2:  VersionVertical,
	}

	versionAndroid[modelZone.AdZoneShortContainerAnswer] = map[string]string{
		creativedb.TemplateCardAppFeedWord:                   VersionShortContainer,
		creativedb.TemplateAnswerRecommendAppCardSmallImage:  VersionShortContainer,
		creativedb.TemplateAnswerRecommendAppCardMultiImages: VersionShortContainer,
		creativedb.TemplateCardAppFeedVideo:                  VersionShortContainer,
		creativedb.TemplateWindowAppFeed:                     VersionShortContainer,
		creativedb.TemplateHaveLive:                          VersionShortContainer,
		creativedb.TemplateNoLive:                            VersionShortContainer,
		creativedb.TargetTypeNative:                          VersionShortContainer,
		creativedb.TemplateVerticalVideo:                     VersionVertical,
		creativedb.TemplateVerticalImage:                     VersionVertical,
		creativedb.TemplateVerticalVideoV2:                   VersionVertical,
		creativedb.TemplateVerticalImageV2:                   VersionVertical,
	}

	versionIOS[modelZone.AdZoneShortContainerAnswer] = map[string]string{
		creativedb.TemplateCardAppFeedWord:                   VersionShortContainer,
		creativedb.TemplateAnswerRecommendAppCardSmallImage:  VersionShortContainer,
		creativedb.TemplateAnswerRecommendAppCardMultiImages: VersionShortContainer,
		creativedb.TemplateCardAppFeedVideo:                  VersionShortContainer,
		creativedb.TemplateWindowAppFeed:                     VersionShortContainer,
		creativedb.TemplateHaveLive:                          VersionShortContainer,
		creativedb.TemplateNoLive:                            VersionShortContainer,
		creativedb.TargetTypeNative:                          VersionShortContainer,
		creativedb.TemplateVerticalVideo:                     VersionVertical,
		creativedb.TemplateVerticalImage:                     VersionVertical,
		creativedb.TemplateVerticalVideoV2:                   VersionVertical,
		creativedb.TemplateVerticalImageV2:                   VersionVertical,
	}

	versionAndroid[modelZone.AdZoneShortContainerArticle] = map[string]string{
		creativedb.TemplateCardAppFeedWord:                   VersionShortContainer,
		creativedb.TemplateAnswerRecommendAppCardSmallImage:  VersionShortContainer,
		creativedb.TemplateAnswerRecommendAppCardMultiImages: VersionShortContainer,
		creativedb.TemplateCardAppFeedVideo:                  VersionShortContainer,
		creativedb.TemplateWindowAppFeed:                     VersionShortContainer,
		creativedb.TemplateHaveLive:                          VersionShortContainer,
		creativedb.TemplateNoLive:                            VersionShortContainer,
		creativedb.TargetTypeNative:                          VersionShortContainer,
		creativedb.TemplateVerticalVideo:                     VersionVertical,
		creativedb.TemplateVerticalImage:                     VersionVertical,
		creativedb.TemplateVerticalVideoV2:                   VersionVertical,
		creativedb.TemplateVerticalImageV2:                   VersionVertical,
	}
	versionIOS[modelZone.AdZoneShortContainerArticle] = map[string]string{
		creativedb.TemplateCardAppFeedWord:                   VersionShortContainer,
		creativedb.TemplateAnswerRecommendAppCardSmallImage:  VersionShortContainer,
		creativedb.TemplateAnswerRecommendAppCardMultiImages: VersionShortContainer,
		creativedb.TemplateCardAppFeedVideo:                  VersionShortContainer,
		creativedb.TemplateWindowAppFeed:                     VersionShortContainer,
		creativedb.TemplateHaveLive:                          VersionShortContainer,
		creativedb.TemplateNoLive:                            VersionShortContainer,
		creativedb.TargetTypeNative:                          VersionShortContainer,
		creativedb.TemplateVerticalVideo:                     VersionVertical,
		creativedb.TemplateVerticalImage:                     VersionVertical,
		creativedb.TemplateVerticalVideoV2:                   VersionVertical,
		creativedb.TemplateVerticalImageV2:                   VersionVertical,
	}

	versionAndroid[modelZone.AdZoneAppSearchPage] = map[string]string{
		creativedb.TargetTypeAndroid:       Version33Download,
		creativedb.TemplateVerticalVideo:   VersionVertical,
		creativedb.TemplateVerticalImage:   VersionVertical,
		creativedb.TemplateVerticalVideoV2: VersionVertical,
		creativedb.TemplateVerticalImageV2: VersionVertical,
	}
	versionIOS[modelZone.AdZoneAppSearchPage] = map[string]string{
		creativedb.TargetTypeIOS:           Version33Download,
		creativedb.TemplateVerticalVideo:   VersionVertical,
		creativedb.TemplateVerticalImage:   VersionVertical,
		creativedb.TemplateVerticalVideoV2: VersionVertical,
		creativedb.TemplateVerticalImageV2: VersionVertical,
	}

	appVersion := &AppVersion{
		versionAndroid: versionAndroid,
		versionIOS:     versionIOS,
	}
	return appVersion
}

func (av *AppVersion) Version(adZoneID int64, platform int64) map[string]string {
	switch platform {
	case modelContext.PlatformTypeIOS:
		return av.versionIOS[adZoneID]
	case modelContext.PlatformTypeAndroid:
		return av.versionAndroid[adZoneID]
	default:
		return nil
	}
}

func IsStyle10(zoneID int64, v string) bool {
	return zoneID == modelZone.AdZoneAppFeed && !version.Compare(v, StyleAfter10) && version.Compare(v, style10)
}
