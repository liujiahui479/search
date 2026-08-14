package item

const Ok = "ok"

const (
	ServiceTimeout               = "service_timeout"
	NormalBlankAd                = "normal_blank_ad"
	AdFlowFilter                 = "ad_flow_filter"
	AdFlowInternalAdFilter       = "ad_flow_internal_ad_filter"
	GloryBottom                  = "glory_bottom"
	ThirdPrefetchAuditAd         = "third_prefetch_audit_ad"
	ThirdPrefetchEmpty           = "third_prefetch_empty"
	ThirdOnlyRequest             = "third_only_request"
	ThirdHuichuan                = "third_huichuan"
	ThirdTemplateVersion         = "third_template_version"
	ThirdNoCreative              = "third_no_creative"
	ThirdNoLanding               = "third_no_landing"
	ThirdNoDeeplink              = "third_no_deeplink"
	ThirdNoVideoSize             = "third_no_video_size"
	ThirdNoVideoCover            = "third_no_video_cover"
	ThirdNoVideoDuration         = "third_no_video_duration"
	ThirdNoVideoID               = "third_no_video_id"
	ThirdNoVideoData             = "third_no_video_data"
	ThirdNoTemplate              = "third_no_template"
	ThirdNoCreativeID            = "third_no_creative_id"
	ThirdNoCreativeBrand         = "third_no_creative_brand"
	ThirdNoCreativeLogo          = "third_no_creative_logo"
	ThirdNoCreativeImage         = "third_no_creative_img"
	ThirdNoCreativeGIFImage      = "third_no_creative_gif_img"
	ThirdNoCreativeBottomImg     = "third_no_creative_bottom_img"
	ThirdNoCreativeTitle         = "third_no_creative_title"
	ThirdNoCreativeDescription   = "third_no_creative_description"
	ThirdNoCreativeEnoughGallery = "third_no_creative_gallery"
	ThirdRTBBidFloor             = "third_rtb_bidfloor_filter"
	ThirdClose                   = "third_close_filter"
	ThirdNegativeFeedback        = "third_negative_feedback_filter"
	ThirdFrequency               = "third_frequency_filter"
	ThirdMachineAudit            = "third_machine_audit"
	ThirdManualAudit             = "third_manual_audit"
	ThirdSimilarFreq             = "third_similar_freq"
	ThirdCreativeEmpty           = "third_creative_empty"
	ThirdSpecialDaySecurity      = "third_special_day_security"
	ThirdBlackImage              = "third_black_img"
	ThirdQuickApp                = "third_quick_app"
	ThirdAPKLanding              = "third_apk_landing"
	ThirdReward                  = "third_reward_filter"
	ThirdRewardSameApp           = "third_reward_same"
	ThirdFeedVerticalIMG         = "third_feed_vertical_img"
	ThirdZpHighValueYieldPD      = "zp_high_value_yield_pd"
	ThirdBidLossCache            = "third_bid_loss_cache"
	ThirdGuardians               = "third_guardians"
)

const (
	PartyIDGlory  int64 = -1
	PartyIDPlutus int64 = -2
	PartyIDZplus  int64 = -3
	PartyIDThird  int64 = -4
)

const LowerPriority = -1

const (
	MacroAuctionPriceURLSafe   = "__AUCTION_PRICE__"
	MacroInnerWinPriceURL      = "__WIN_PRICE__"
	MacroThirdInnerWinPriceURL = "__AUCTION_PRICE_THIRD__"
)

const (
	AdTypeAd      int64 = 1
	AdTypeContent int64 = 2
)

const (
	FlipLevel1st     = 5
	FlipLevelHighest = 1000
)
