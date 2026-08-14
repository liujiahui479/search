package videoinfodb

import (
	"context"

	"git.in.zhihu.com/thrift-go/video_board_thrift"
)

type videoKV struct {
	service video_board_thrift.VideoBoardService
}

func NewVideoKV(service video_board_thrift.VideoBoardService) *videoKV {
	return &videoKV{
		service: service,
	}
}

func (v *videoKV) Get(ctx context.Context, keys []int64) (map[int64]*video_board_thrift.Video, error) {
	request := video_board_thrift.BatchGetVideoParam{}
	request.Context = &video_board_thrift.Context{}
	request.Context.InvokeSource = video_board_thrift.InvokeSource_AD_BIDDING
	withFields := make([]string, 0, 1)
	withFields = append(withFields, "video_media_field")
	request.WithFields = &withFields

	request.Ids = append(request.Ids, keys...)

	res, err := v.service.BatchGetVideoV2(ctx, &request)
	if err != nil {
		return nil, err
	}
	return res, nil
}

func (v *videoKV) Set(ctx context.Context, kvs map[int64]*video_board_thrift.Video) error {
	return nil
}

func (v *videoKV) Del(ctx context.Context, keys []int64) error {
	return nil
}
