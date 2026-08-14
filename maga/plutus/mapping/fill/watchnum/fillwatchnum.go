package watchnum

import (
	"context"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/creativeactiondb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/mapping"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"

	"git.in.zhihu.com/go/base/telemetry/log"
	"github.com/chenyanchen/db"
)

// @TYPE: mapping
type FillWatchNumLogic struct {
	*mapping.Paginator

	CreativeActionKV db.KV[creativeactiondb.Key, *plutusModel.ActionData] `inject:"creativeActionKV"`
}

func (p *FillWatchNumLogic) InitLogic(name string, config map[string]string) (any, error) {
	p.Paginator = mapping.NewPaginator(name, config)
	p.Func = p.fill
	return p, nil
}

func (p *FillWatchNumLogic) fill(ctx context.Context, _ *model.FrameRequestContext, _ *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	for _, item := range items {

		creativeActionKV, err := p.CreativeActionKV.Get(ctx,
			creativeactiondb.Key{
				Date:       time.Now().Format("20060102"),
				CreativeID: plutusModel.GetCreativeID(ctx, item),
			})
		if err != nil {
			log.Errorf(ctx, "[FillWatchNumLogic] creativeID: %d getCreativeAction fail error:%v", plutusModel.GetCreativeID(ctx, item), err)
			continue
		}
		plutusModel.SetCurDateClick(ctx, item, creativeActionKV.Clicks)
		plutusModel.SetCurDateView(ctx, item, creativeActionKV.Views)
	}

	return items, nil
}
