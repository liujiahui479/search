package preview

type CacheRespKeyword struct {
	Title       *string `json:"title"`
	Desc        *string `json:"desc"`
	Image       *string `json:"image"`
	ImageRatio  *string `json:"image_ratio"`
	KeywordDesc *string `json:"keyword_desc"`
}
