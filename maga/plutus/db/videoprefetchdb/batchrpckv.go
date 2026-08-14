package videoprefetchdb

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/util/cache"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/one-rpc-go/thrift-video-board/video_board_thrift"
)

type RPCKV struct {
	Cache            cache.Cache                          `inject:"cache"`
	VideoBoardClient video_board_thrift.VideoBoardService `inject:"video"`
}

func NewRPCKV(videoBoardClient video_board_thrift.VideoBoardService) (*RPCKV, error) {
	store := &RPCKV{
		VideoBoardClient: videoBoardClient,
	}

	return store, nil
}

func (s *RPCKV) InitKV(c map[string]string) (any, error) {
	if s.Cache.Capacity > 0 {
		return cache.NewBatchCache[int64, *video_board_thrift.VideoDownloadMeta](s.Cache, s)
	}
	return s, nil
}

func (s *RPCKV) Get(ctx context.Context, videoIDs []int64) (map[int64]*video_board_thrift.VideoDownloadMeta, error) {

	param := s.constructRequest(videoIDs)

	res, err := s.VideoBoardClient.BatchGetVideoDownloadInfo(ctx, param)
	if err != nil {
		log.Errorf(ctx, "[RPCKV] videoID:%d get video download by rpc err: %+v", videoIDs, err)
		return nil, err
	}

	videoDownloads := make(map[int64]*video_board_thrift.VideoDownloadMeta, len(videoIDs))
	for _, videoID := range videoIDs {
		if videoDownload, ok := res[videoID]; ok {
			playlistInfo := videoDownload.DownloadMedia

			if playlistInfo["HD"] == nil || playlistInfo["LD"] == nil || playlistInfo["SD"] == nil {
				continue
			}
			videoDownloads[videoID] = videoDownload
		}
	}
	return videoDownloads, nil
}

func (s *RPCKV) Set(ctx context.Context, kvs map[int64]*video_board_thrift.VideoDownloadMeta) error {
	panic("not implemented")
}

func (s *RPCKV) Del(ctx context.Context, videoIDs []int64) error {
	panic("not implemented")
}

func (s *RPCKV) constructRequest(videoID []int64) *video_board_thrift.VideoDownloadParam {
	videoParma := video_board_thrift.NewVideoDownloadParam()
	videoParma.Ids = videoID
	videoParma.Context = &video_board_thrift.Context{
		InvokeSource: video_board_thrift.InvokeSource_AD_BIDDING,
	}
	return videoParma
}
