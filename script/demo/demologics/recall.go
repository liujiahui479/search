package demologics

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/recall"
	"git.in.zhihu.com/one-rpc-go/thrift-plutus_adindex_thrift/plutus_adindex_thrift"
)

type DemoRecall struct {
	*recall.Logger

	Index plutus_adindex_thrift.AdIndexService `inject:"adIndex"`
}

func (r *DemoRecall) InitLogic(name string, config map[string]string) (any, error) {
	r.Logger = recall.NewLogger(name, config)
	r.LogFunc = r.getList
	return r, nil
}

func (r *DemoRecall) getList(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	user *model.FrameUser,
) ([]*model.FrameItem, error) {
	result := make([]*model.FrameItem, 0)

	return result, nil
}
