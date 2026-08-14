package item

type ZplusExtraInfo struct {
	IsCard                    bool              `json:"is_card"`
	ZocaServingLevel          int8              `json:"zm_serving_level,omitempty"`
	PreciseServingLevel       int8              `json:"zm_precise_serving_level,omitempty"`
	ID                        string            `json:"id"`
	PromotionInfo             string            `json:"promotion_info,omitempty"`
	AssingerInfoV3            string            `json:"assigner_info_v3,omitempty"`
	TopstoryInfo              string            `json:"topstory_info,omitempty"`
	Parameters                string            `json:"parameters,omitempty"`
	Sign                      string            `json:"sign,omitempty"`
	ActivityInfo              string            `json:"activity_info,omitempty"`
	EndPointTrack             string            `json:"-"`
	BillboardMobileExperiment map[string]string `json:"mobile_experiment"`
	NewAsset                  string            `json:"new_asset"`
	VoteupCount               string            `json:"-"`
	ClickTracks               []string          `json:"click_tracks"`
	ViewTracks                []string          `json:"view_tracks"`
	ViewXTracks               []string          `json:"view_x_tracks"`
	DeliverXTracks            []string          `json:"deliver_x_tracks"`
	ImpressionTracks          []string          `json:"impression_tracks"`
	ConversionTracks          []string          `json:"conversion_tracks"`
	CloseTracks               []string          `json:"close_tracks,omitempty"`
	TopstoryTracks            []string          `json:"topstory_tracks,omitempty"`
	VideoTracks               []string          `json:"video_tracks,omitempty"`
	VideoPlayTracks           []string          `json:"video_play_tracks"`
	DebugTracks               []string          `json:"debug_tracks"`
	ViewAsClickTm             int64             `json:"view_as_click_tm"`
}

type ZplusNewAsset struct {
	ID               int64             `json:"id"`
	BrandName        string            `json:"brand_name"`
	BrandLogo        string            `json:"brand_logo"`
	Title            string            `json:"title"`
	Desc             string            `json:"desc"`
	ImgSize          int64             `json:"img_size"`
	LandingUrl       string            `json:"landing_url"`
	Cta              string            `json:"cta"`
	ImgFullScreen    bool              `json:"img_full_screen"`
	Imgs             []string          `json:"imgs"`
	Icon             string            `json:"icon"`
	IconStyle        map[string]string `json:"icon_style"`
	UpVoteUserImgs   []string          `json:"up_vote_user_imgs"`
	UpVoteDesc       string            `json:"up_vote_desc"`
	AuthorFullName   string            `json:"author_full_name"`
	AuthorAvatarPath string            `json:"author_avatar_path"`
	AdvertiserTag    string            `json:"advertiser_tag"`
}
