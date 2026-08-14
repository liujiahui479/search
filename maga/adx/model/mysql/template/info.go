package template

import (
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/launch"
	"math/rand"
)

type Info struct {
	AdxTemplateID     int64         `json:"adx_template_id"`
	ImageRatio        *ImageRatio   `json:"image_ratio"`
	FullScreen        bool          `json:"full_screen,omitempty"`
	VideoPlayDuration int64         `json:"video_play_duration,omitempty"`
	MultiImageRatio   []*ImageRatio `json:"multi_image_ratio,omitempty"`
	IsAppLaunch       bool          `json:"is_inapp_launch,omitempty"`
}

func (i *Info) IsInAppLaunch() bool {
	if i == nil {
		return false
	}
	return i.IsAppLaunch
}

func (i *Info) GetVideoPlayDuration() int64 {
	if i == nil || i.VideoPlayDuration < VideoPlayDuration5Seconds {
		return VideoPlayDuration3Seconds
	}
	return VideoPlayDuration5Seconds
}

func (i *Info) GetFullScreen() bool {
	if i == nil {
		return false
	}
	return i.FullScreen
}

func (i *Info) GetRandImageRatio() *ImageRatio {
	if i == nil || len(i.MultiImageRatio) == 0 {
		return nil
	}
	return i.MultiImageRatio[rand.Intn(len(i.MultiImageRatio))]
}

func (i *Info) GetMultiImageRatio() []*launch.SizeWrapper {
	if i == nil || len(i.MultiImageRatio) == 0 {
		return nil
	}
	res := make([]*launch.SizeWrapper, 0, len(i.MultiImageRatio))
	for _, r := range i.MultiImageRatio {
		res = append(res, &launch.SizeWrapper{
			Size: &launch.Size{
				Width:  r.Width,
				Height: r.Height,
			},
		})
	}
	return res
}

func (i *Info) IsFullScreen() bool {
	if i == nil {
		return false
	}
	return i.FullScreen
}
