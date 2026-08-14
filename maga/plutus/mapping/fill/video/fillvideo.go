package video

import (
	"context"
	"fmt"

	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/go/base/zae"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/creativedb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/mapping"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"

	"git.in.zhihu.com/one-rpc-go/thrift-video-board/video_board_thrift"
	"github.com/chenyanchen/db"
)

const (
	videoBoardKVFail = "%s.video_board_kv_fail.%d.count"
)

type FillVideoLogic struct {
	*mapping.Paginator

	VideoKV         db.BatchKV[int64, *video_board_thrift.VideoMeta]         `inject:"videoKV"`
	VideoPrefetchKV db.BatchKV[int64, *video_board_thrift.VideoDownloadMeta] `inject:"videoPrefetchKV"`
}

func NewFillVideoLogic(
	name string,
	config map[string]string,
	videoKV db.BatchKV[int64, *video_board_thrift.VideoMeta],
	videoPrefetchKV db.BatchKV[int64, *video_board_thrift.VideoDownloadMeta],
) *FillVideoLogic {
	res := &FillVideoLogic{
		Paginator:       mapping.NewPaginator(name, config),
		VideoKV:         videoKV,
		VideoPrefetchKV: videoPrefetchKV,
	}
	res.Func = res.fill
	return res
}

func (p *FillVideoLogic) InitLogic(name string, config map[string]string) (any, error) {
	p.Paginator = mapping.NewPaginator(name, config)
	p.Func = p.fill
	return p, nil
}

func (p *FillVideoLogic) fill(ctx context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	prefetch := requestCtx.GetBizContext().Prefetch
	videoIDs := getVideoIDs(ctx, items, plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).FullSize, plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).NonFullSize)

	if prefetch {
		if videoDownloadMeta, err := p.VideoPrefetchKV.Get(ctx, videoIDs); err == nil {
			for _, item := range items {
				videoID := plutusModel.GetVideoID(ctx, item)
				if v, ok := videoDownloadMeta[videoID]; !ok {
					statsd.Increment(fmt.Sprintf(videoBoardKVFail, zae.Service(), videoID))
					continue
				} else {
					plutusModel.SetVideoPrefetch(ctx, item, v)
				}
			}
		}
	} else {
		if videoMeta, err := p.VideoKV.Get(ctx, videoIDs); err == nil {
			for _, item := range items {
				videoID := plutusModel.GetVideoID(ctx, item)
				if v, ok := videoMeta[videoID]; !ok {
					statsd.Increment(fmt.Sprintf(videoBoardKVFail, zae.Service(), videoID))
					continue
				} else {
					plutusModel.SetVideo(ctx, item, v)
				}
			}
		}
	}

	return items, nil
}

func getVideoIDs(
	ctx context.Context,
	items []*model.FrameItem,
	fullSize, nonFullSize string,
) []int64 {
	videoIDs := make([]int64, 0, len(items))
	for _, item := range items {

		if videoID := getVideoID(ctx, item, fullSize, nonFullSize); videoID > 0 {
			videoIDs = append(videoIDs, videoID)
		}
	}
	return videoIDs
}

func getVideoID(ctx context.Context, item *model.FrameItem, fullSize, nonFullSize string) int64 {
	var videoID int64
	var render *creativedb.LogoInfo

	templateName := plutusModel.GetIndexCreative(ctx, item).GetTemplateName()

	if vID := plutusModel.GetCreativeInfo(ctx, item).VideoIDInt64; vID > 0 {
		videoID = vID
		plutusModel.SetVideoID(ctx, item, videoID)
	} else if creativedb.IsVideoMultiTemplate(templateName) {

		videoID, render = mapping.NewAdaptor(fullSize, nonFullSize).Adapt(&plutusModel.GetCreativeInfo(ctx, item).AssetStruct, templateName)
		plutusModel.SetRender(ctx, item, render)
		plutusModel.SetVideoID(ctx, item, videoID)
	}
	return videoID
}
