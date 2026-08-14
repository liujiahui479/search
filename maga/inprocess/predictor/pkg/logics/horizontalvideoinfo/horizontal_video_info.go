package horizontalvideoinfo

import (
	"context"

	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/pb-go/ad-proto/ad"
	"git.in.zhihu.com/thrift-go/video_board_thrift"

	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/util"
)

type HorizontalVideoInfo struct {
	*model.FrameMappingLogic
	kv db.BatchKV[int64, *video_board_thrift.Video]
}

func NewHorizontalVideoInfo(name string, config map[string]string, kv db.BatchKV[int64, *video_board_thrift.Video]) *HorizontalVideoInfo {
	l := &HorizontalVideoInfo{
		FrameMappingLogic: model.NewFrameMappingLogic(name, config),
		kv:                kv,
	}
	l.MappingFunc = l.getItemFeature
	return l
}

func (r *HorizontalVideoInfo) getItemFeature(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	ids := make([]int64, 0, len(items))
	for _, item := range items {
		videoID := util.GetVideoIDHorizontal(ctx, item)
		if videoID != 0 {
			ids = append(ids, videoID)
		}
	}

	res, err := r.kv.Get(ctx, ids)
	if err != nil {
		log.Error(ctx, "HorizontalVideoInfo get feature failed")
		return err
	}
	for _, item := range items {
		videoIDHorizontal := util.GetVideoIDHorizontal(ctx, item)
		if v, ok := res[videoIDHorizontal]; ok && v != nil && v.GetMeta() != nil && v.GetMeta().GetResolution() != nil {
			videoWidth := float64(v.GetMeta().GetResolution().GetWidth())
			videoHeight := float64(v.GetMeta().GetResolution().GetHeight())
			videoDuration := v.GetMeta().GetDuration()
			t := &ad.VideoMeta{
				VideoWidth:    &videoWidth,
				VideoHeight:   &videoHeight,
				VideoDuration: &videoDuration,
				VideoId:       &videoIDHorizontal,
			}
			item.SetMap(ctx, util.HorizontalVideoInfo, t)
		}
	}
	return nil
}
