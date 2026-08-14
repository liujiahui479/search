package videoboard

import (
	"git.in.zhihu.com/ad-engine/tower/maga/resource/rpc/thrift"

	"git.in.zhihu.com/one-rpc-go/thrift-video-board/video_board_thrift"
)

type VideoBoard struct{}

func (v *VideoBoard) GenerateResource(name string, config map[string]string) (any, error) {
	thriftClient, err := thrift.NewThriftClient(name, config)
	if err != nil {
		return nil, err
	}
	return video_board_thrift.NewVideoBoardServiceClient(thriftClient), nil
}
