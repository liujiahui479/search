package adxthirdadzone

import "git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"

type Extension struct {
	Width            *int64 `json:"width,omitempty"`
	Height           *int64 `json:"height,omitempty"`
	ImageRatioWidth  *int64 `json:"image_ratio_width"`
	ImageRatioHeight *int64 `json:"image_ratio_height"`
	AdCount          *int64 `json:"ad_count,omitempty"`
	ExpireInterval   *int64 `json:"expire_interval,omitempty"`
}

func (e *Extension) GetWidthHeight() (int64, int64) {
	if e == nil {
		return 0, 0
	}
	if e.Width == nil || e.Height == nil {
		return 0, 0
	}
	return typeconv.ToValue(e.Width), typeconv.ToValue(e.Height)
}
