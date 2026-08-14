package videoboarddb

import (
	"context"

	"git.in.zhihu.com/one-rpc-go/thrift-video-board/video_board_thrift"

	"git.in.zhihu.com/ad-engine/tower/maga/util/cache"
	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"
)

type RPCKV struct {
	Cache  cache.Cache                          `inject:"cache"`
	Client video_board_thrift.VideoBoardService `inject:"rpc"`
}

func (r *RPCKV) InitKV(_ map[string]string) (any, error) {
	if r.Cache.Capacity > 0 {
		return cache.NewCache[int64, *video_board_thrift.VideoMeta](r.Cache, r)
	}
	return r, nil
}

func (r *RPCKV) Get(ctx context.Context, videoID int64) (*video_board_thrift.VideoMeta, error) {
	reqParam := r.constructRequestParam(videoID)
	result, err := r.Client.BatchGetVideo(ctx, reqParam)
	if err != nil {
		return nil, err
	}
	return result[videoID], nil
}

func (r *RPCKV) Set(_ context.Context, _ int64, _ *video_board_thrift.VideoMeta) error {
	return nil
}

func (r *RPCKV) Del(_ context.Context, _ int64) error {
	return nil
}

func (r *RPCKV) constructRequestParam(videoID int64) *video_board_thrift.BatchGetVideoParam {
	return &video_board_thrift.BatchGetVideoParam{
		Ids: []int64{videoID},
		Context: &video_board_thrift.Context{
			InvokeSource: video_board_thrift.InvokeSource_AD_BRAND,
		},
		WithFields: typeconv.ToPointer([]string{
			video_board_thrift.PlayMediaField,
			video_board_thrift.VideoMediaField,
		}),
		PlayMediaFormat: "mp4",
	}
}
