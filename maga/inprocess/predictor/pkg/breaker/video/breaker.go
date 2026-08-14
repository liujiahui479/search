package video

import (
	"context"

	"git.in.zhihu.com/thrift-go/video_board_thrift"
	"github.com/chenyanchen/breaker"
)

type videoBreaker struct {
	service video_board_thrift.VideoBoardService
	breaker breaker.Breaker
}

func (v videoBreaker) BatchGetVideoV2(ctx context.Context, param *video_board_thrift.BatchGetVideoParam) (r map[int64]*video_board_thrift.Video, err error) {
	err = v.breaker.Do(func() (innerErr error) {
		r, innerErr = v.service.BatchGetVideoV2(ctx, param)
		return innerErr
	})
	return
}

func (v videoBreaker) BatchGetAttachedMedia(ctx context.Context, param *video_board_thrift.GetAttachedMediaParam) (r map[string]*video_board_thrift.AttachedMedia, err error) {
	err = v.breaker.Do(func() (innerErr error) {
		r, innerErr = v.service.BatchGetAttachedMedia(ctx, param)
		return innerErr
	})
	return
}

func (v videoBreaker) GetUploadTokenV2(ctx context.Context, param *video_board_thrift.GetUploadTokenParamV2) (r *video_board_thrift.UploadTokenV2, err error) {
	err = v.breaker.Do(func() (innerErr error) {
		r, innerErr = v.service.GetUploadTokenV2(ctx, param)
		return innerErr
	})
	return
}

func (v videoBreaker) CreateVideo(ctx context.Context, param *video_board_thrift.CreateVideoParam) (r int64, err error) {
	err = v.breaker.Do(func() (innerErr error) {
		r, innerErr = v.service.CreateVideo(ctx, param)
		return innerErr
	})
	return
}

func (v videoBreaker) GetVideoStatusV2(ctx context.Context, param *video_board_thrift.GetStatusParam) (r *video_board_thrift.VideoStatusV2, err error) {
	err = v.breaker.Do(func() (innerErr error) {
		r, innerErr = v.service.GetVideoStatusV2(ctx, param)
		return innerErr
	})
	return
}

func (v videoBreaker) SetVideoCover(ctx context.Context, param *video_board_thrift.SetVideoCoverParam) (err error) {
	err = v.breaker.Do(func() (innerErr error) {
		err = v.service.SetVideoCover(ctx, param)
		return innerErr
	})
	return
}

func (v videoBreaker) ResetVideoCover(ctx context.Context, videoID int64, context *video_board_thrift.Context) (err error) {
	err = v.breaker.Do(func() (innerErr error) {
		err = v.service.ResetVideoCover(ctx, videoID, context)
		return innerErr
	})
	return
}

func (v videoBreaker) GetVideoTrialStatus(ctx context.Context, videoID int64) (r video_board_thrift.VideoStatus, err error) {
	err = v.breaker.Do(func() (innerErr error) {
		r, innerErr = v.service.GetVideoTrialStatus(ctx, videoID)
		return innerErr
	})
	return
}

func (v videoBreaker) VipVideoEdit(ctx context.Context, param *video_board_thrift.VipVideoEditParam) (r int64, err error) {
	err = v.breaker.Do(func() (innerErr error) {
		r, innerErr = v.service.VipVideoEdit(ctx, param)
		return innerErr
	})
	return
}

func (v videoBreaker) SyncAlgorithmResult_(ctx context.Context, param *video_board_thrift.AlgorithmResultParam) (err error) {
	err = v.breaker.Do(func() (innerErr error) {
		err = v.service.SyncAlgorithmResult_(ctx, param)
		return innerErr
	})
	return
}

func (v videoBreaker) BatchGetVideoDownloadInfo(ctx context.Context, param *video_board_thrift.VideoDownloadParam) (r map[int64]*video_board_thrift.VideoDownloadMeta, err error) {
	err = v.breaker.Do(func() (innerErr error) {
		r, innerErr = v.service.BatchGetVideoDownloadInfo(ctx, param)
		return innerErr
	})
	return
}

func (v videoBreaker) GetVideoSnapshot(ctx context.Context, videoID int64) (r []*video_board_thrift.VideoSnapshotMeta, err error) {
	err = v.breaker.Do(func() (innerErr error) {
		r, innerErr = v.service.GetVideoSnapshot(ctx, videoID)
		return innerErr
	})
	return
}

func (v videoBreaker) DeleteCommunityVideo(ctx context.Context, param *video_board_thrift.VideoOperateParam) (err error) {
	err = v.breaker.Do(func() (innerErr error) {
		err = v.service.DeleteCommunityVideo(ctx, param)
		return innerErr
	})
	return
}

func (v videoBreaker) ResumeCommunityVideo(ctx context.Context, param *video_board_thrift.VideoOperateParam) (err error) {
	err = v.breaker.Do(func() (innerErr error) {
		err = v.service.ResumeCommunityVideo(ctx, param)
		return innerErr
	})
	return
}

func (v videoBreaker) UploadVideoCaption(ctx context.Context, param *video_board_thrift.UploadVideoCaptionParam) (r bool, err error) {
	err = v.breaker.Do(func() (innerErr error) {
		r, innerErr = v.service.UploadVideoCaption(ctx, param)
		return innerErr
	})
	return
}

func (v videoBreaker) SubmitVideoAsrTask(ctx context.Context, param *video_board_thrift.SubmitVideoAsrTaskParam) (r bool, err error) {
	err = v.breaker.Do(func() (innerErr error) {
		r, innerErr = v.service.SubmitVideoAsrTask(ctx, param)
		return innerErr
	})
	return
}

func (v videoBreaker) BatchGetVideo(ctx context.Context, param *video_board_thrift.BatchGetVideoParam) (r map[int64]*video_board_thrift.VideoMeta, err error) {
	err = v.breaker.Do(func() (innerErr error) {
		r, innerErr = v.service.BatchGetVideo(ctx, param)
		return innerErr
	})
	return
}

func (v videoBreaker) GetUploadToken(ctx context.Context, param *video_board_thrift.GetUploadTokenParam) (r *video_board_thrift.UploadToken, err error) {
	err = v.breaker.Do(func() (innerErr error) {
		r, innerErr = v.service.GetUploadToken(ctx, param)
		return innerErr
	})
	return
}

func (v videoBreaker) GetVideoStatus(ctx context.Context, videoID int64) (r video_board_thrift.VideoStatus, err error) {
	err = v.breaker.Do(func() (innerErr error) {
		r, innerErr = v.service.GetVideoStatus(ctx, videoID)
		return innerErr
	})
	return
}

func (v videoBreaker) CreateVideoByURL(ctx context.Context, param *video_board_thrift.CreateVideoByUrlParam) (r int64, err error) {
	err = v.breaker.Do(func() (innerErr error) {
		r, innerErr = v.service.CreateVideoByURL(ctx, param)
		return innerErr
	})
	return
}

func (v videoBreaker) VideoClip(ctx context.Context, param *video_board_thrift.VideoClipParam) (r int64, err error) {
	err = v.breaker.Do(func() (innerErr error) {
		r, innerErr = v.service.VideoClip(ctx, param)
		return innerErr
	})
	return
}

func NewBreaker(service video_board_thrift.VideoBoardService) *videoBreaker {
	return &videoBreaker{
		service: service,
		breaker: breaker.NewGoogleBreaker(),
	}
}
