package videodb

import (
	"context"

	video_board_thrift "git.in.zhihu.com/one-rpc-go/thrift-video-board/video_board_thrift"
)

type RPCKV struct {
	VideoBoardClient video_board_thrift.VideoBoardService `inject:"video"`
}

func (s *RPCKV) InitKV(c map[string]string) (any, error) {
	return s, nil
}

func (s *RPCKV) Get(ctx context.Context, videoIDs []int64) (map[int64]*video_board_thrift.VideoMeta, error) {

	param := s.constructRequest(videoIDs)

	res, err := s.VideoBoardClient.BatchGetVideo(ctx, param)
	if err != nil {
		return nil, err
	}

	videos := make(map[int64]*video_board_thrift.VideoMeta, len(videoIDs))
	for _, videoID := range videoIDs {
		videoMeta := res[videoID]
		if videoMeta == nil {
			continue
		}
		playlistInfo := videoMeta.PlayMedia

		if playlistInfo == nil || playlistInfo["HD"] == nil || playlistInfo["LD"] == nil || playlistInfo["SD"] == nil {
			continue
		}
		videos[videoID] = res[videoID]
	}
	return videos, nil
}

func (s *RPCKV) Set(ctx context.Context, kvs map[int64]*video_board_thrift.VideoMeta) error {
	panic("not implemented")
}

func (s *RPCKV) Del(ctx context.Context, videoIDs []int64) error {
	panic("not implemented")
}

func (s *RPCKV) constructRequest(videoIDs []int64) *video_board_thrift.BatchGetVideoParam {
	videoParam := video_board_thrift.NewBatchGetVideoParam()
	videoParam.Ids = videoIDs
	videoParam.PlayMediaFormat = "mp4"
	videoParam.Context = &video_board_thrift.Context{
		InvokeSource: video_board_thrift.InvokeSource_AD_BIDDING_OB,
	}
	videoParam.WithFields = &[]string{
		video_board_thrift.PlayMediaField,
		video_board_thrift.VideoMediaField,
	}
	return videoParam
}
