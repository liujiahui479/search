package item

import (
	"strings"

	"git.in.zhihu.com/one-rpc-go/thrift-assigner_engine_thrift/assigner_engine_thrift/ad_v2"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_thrift/assigner_thrift"

	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"
)

type Creative struct {
	CreativeValidates    []func() string
	LandingURL           string
	Image                *string
	ImageRatioExt        *assigner_thrift.ImageRatio
	Image2x              *string
	VideoID              *int64
	Title                *string
	TitleHighLight       *string
	Description          *string
	DescriptionHighLight *string
	Footer               *assigner_thrift.Element
	Cta                  *assigner_thrift.Element
	Brand                *Brand
	Button               *string
	Prefetch             *assigner_thrift.Prefetch
	Resource             *assigner_thrift.Resource
	ActionButton         *bool
	ProtoInfo            *assigner_thrift.ProtoInfo
	Gallery              []*assigner_thrift.ImageAsset
	ThirdCreativeID      *string
	ThirdIndustryID      *string
	ThirdTemplateID      *int64
	ThirdInteractType    *string
	ThirdSimScore        float64
	AppPromotionURL      *string
	ImageBottom          *string
	NativeURL            *string
	DeepURL              *string
	Recommend            *assigner_thrift.Recommend
	Sponsor              *assigner_thrift.Sponsor
	Activity             *assigner_thrift.Activity
	ShowNum              *assigner_thrift.ShowNum
	CreativeID           *int64
	AppInfo              *assigner_thrift.AppInfo
	VideoWatchNum        *int64
	Window               *assigner_thrift.Window
	Canvas               map[string]string
	ThirdSDKInfo         *string
	VideoSpec            *ad_v2.VideoSpec
	VideoData            *ad_v2.VideoInfo
	PackageName          *string
	Icon                 *string
	GifImage             *string
	ImgPos               *int64
	ImgMatch             *int64
	ImgFullscreen        *bool
	IntelSplice          *bool
	PrefetchGroupKey     *string
	MaskSwitch           *string
	ZhihuDealID          *int64
	FullScreen           bool
	DownloadInfo         *ad_v2.DownloadInfo
	DarkAssetKey         string
	IsGeneralDarkAsset   bool
	Coupon               *ad_v2.Coupon
	AnimateStyleType     int
	AnimateStyleConfig   *ad_v2.AnimateStyleConfig
	WeChatDeepLink       *string
}

func (c *Creative) GetWeChatDeepLink() string {
	if c.WeChatDeepLink == nil {
		return ""
	}
	return typeconv.ToValue(c.WeChatDeepLink)
}

func (c *Creative) GetTitle() string {
	if c.Title == nil {
		return ""
	}
	return typeconv.ToValue(c.Title)
}

func (c *Creative) GetDescription() string {
	if c.Description == nil {
		return ""
	}
	return typeconv.ToValue(c.Description)
}

func (c *Creative) GetPackageName() string {
	if c.PackageName == nil {
		return ""
	}
	return typeconv.ToValue(c.PackageName)
}

func (c *Creative) IsEleMe() bool {

	if c.PackageName != nil && *c.PackageName != "" {
		return *c.PackageName == "me.ele" || *c.PackageName == "me.ele.ios.eleme"
	}
	if c.DeepURL != nil && *c.DeepURL != "" {
		return strings.HasPrefix(*c.DeepURL, "eleme://extlink/landing")
	}
	return false
}

func (c *Creative) GetImage() string {
	if c.Image == nil {
		return ""
	}
	return typeconv.ToValue(c.Image)
}

func (c *Creative) GetDeepURL() string {
	if c.DeepURL == nil {
		return ""
	}
	return typeconv.ToValue(c.DeepURL)
}

func (c *Creative) GetAPPName() string {
	if c.DownloadInfo == nil {
		return ""
	}
	return c.DownloadInfo.GetAppName()
}

func (c *Creative) GetThirdCreativeID() string {
	if c.ThirdCreativeID == nil {
		return ""
	}
	return typeconv.ToValue(c.ThirdCreativeID)
}

func (c *Creative) GetCreativeID() int64 {
	if c.CreativeID == nil {
		return 0
	}
	return typeconv.ToValue(c.CreativeID)
}

func (c *Creative) GetThirdIndustryID() string {
	if c.ThirdIndustryID == nil {
		return ""
	}
	return typeconv.ToValue(c.ThirdIndustryID)
}

func (c *Creative) GetThirdTemplateID() int64 {
	if c.ThirdTemplateID == nil {
		return 0
	}
	return typeconv.ToValue(c.ThirdTemplateID)
}

func (c *Creative) ValidateBrandName() string {
	if c.Brand == nil || c.Brand.Name == "" {
		return ThirdNoCreativeBrand
	}
	return Ok
}

func (c *Creative) ValidateBrandLogo() string {
	if c.Brand == nil || c.Brand.Logo == "" {
		return ThirdNoCreativeLogo
	}
	return Ok
}

func (c *Creative) ValidateImage() string {
	if c.Image == nil || typeconv.ToValue(c.Image) == "" {
		return ThirdNoCreativeImage
	}
	return Ok
}

func (c *Creative) ValidateGIFImage() string {
	if c.GifImage == nil || typeconv.ToValue(c.GifImage) == "" {
		return ThirdNoCreativeGIFImage
	}
	return Ok
}

func (c *Creative) ValidateTitle() string {
	if c.Title == nil || typeconv.ToValue(c.Title) == "" {
		return ThirdNoCreativeTitle
	}
	return Ok
}

func (c *Creative) ValidateDescription() string {
	if c.Description == nil || typeconv.ToValue(c.Description) == "" {
		return ThirdNoCreativeDescription
	}
	return Ok
}

func (c *Creative) ValidateImageBottom() string {
	if c.Image == nil || typeconv.ToValue(c.Image) == "" {
		if c.ImageBottom == nil || typeconv.ToValue(c.ImageBottom) == "" {
			return ThirdNoCreativeBottomImg
		}
	}
	return Ok
}

func (c *Creative) ValidateGallery() string {
	if len(c.Gallery) != 3 {
		return ThirdNoCreativeEnoughGallery
	}
	return Ok
}

func (c *Creative) ValidateVideoID() string {
	if c.VideoID == nil {
		return ThirdNoVideoID
	}
	return Ok
}

func (c *Creative) ValidateLanding() string {
	if c.LandingURL == "" {
		return ThirdNoLanding
	}
	return Ok
}

func (c *Creative) ValidateDeeplink() string {
	if c.DeepURL == nil || typeconv.ToValue(c.DeepURL) == "" {
		return ThirdNoDeeplink
	}
	return Ok
}

func (c *Creative) ValidateVideoData() string {
	if c.VideoData == nil {
		return ThirdNoVideoData
	}
	return Ok
}

func (c *Creative) ValidateThirdVideoData() string {
	if c.VideoData == nil {
		return ThirdNoVideoData
	}
	if c.VideoData.GetURL() == "" {
		return ThirdNoVideoCover
	}
	if c.VideoData.GetWidth() == 0 || c.VideoData.GetHeight() == 0 {
		return ThirdNoVideoSize
	}
	if c.VideoData.GetDuration() == 0 {
		return ThirdNoVideoDuration
	}
	return Ok
}
