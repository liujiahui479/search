package clicknum

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/mapping"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"

	"git.in.zhihu.com/go/base/telemetry/log"
	"github.com/chenyanchen/db"
)

// @TYPE: mapping
type FillClickNumLogic struct {
	*mapping.Paginator

	CreativeClickKV db.KV[int64, int64] `inject:"creativeClickKV"`
}

func (p *FillClickNumLogic) InitLogic(name string, config map[string]string) (any, error) {
	p.Paginator = mapping.NewPaginator(name, config)
	p.Func = p.fill
	return p, nil
}

func (p *FillClickNumLogic) fill(ctx context.Context, _ *model.FrameRequestContext, _ *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	for _, item := range items {
		creativeClick, err := p.CreativeClickKV.Get(ctx, plutusModel.GetCreativeID(ctx, item))
		if err != nil {
			log.Errorf(ctx, "[FillClickNumLogic] creativeID: %d getCreativeClick fail error:%v", plutusModel.GetCreativeID(ctx, item), err)
			continue
		}
		plutusModel.SetHistoryAllClick(ctx, item, creativeClick)
	}

	return items, nil
}
