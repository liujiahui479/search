package shownum

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/creativedb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/shownumdb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/mapping"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"

	"git.in.zhihu.com/go/base/telemetry/log"
	"github.com/chenyanchen/db"
)

type FillShowNumLogic struct {
	*mapping.Paginator

	ShowNumKV db.KV[shownumdb.Key, *shownumdb.ShowNum] `inject:"showNumKV"`
}

func NewFillShowNumLogic(
	name string,
	config map[string]string,
	showNumKV db.KV[shownumdb.Key, *shownumdb.ShowNum],
) *FillShowNumLogic {
	res := &FillShowNumLogic{
		Paginator: mapping.NewPaginator(name, config),
		ShowNumKV: showNumKV,
	}
	res.Func = res.fill
	return res
}

func (p *FillShowNumLogic) InitLogic(name string, config map[string]string) (any, error) {
	p.Paginator = mapping.NewPaginator(name, config)
	p.Func = p.fill
	return p, nil
}

func (p *FillShowNumLogic) fill(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	for _, item := range items {
		contentType := plutusModel.GetCreativeInfo(ctx, item).ContentType
		contentID := plutusModel.GetCreativeInfo(ctx, item).EntityID
		if contentID <= 0 {
			continue
		}

		if contentType == creativedb.ContentTypeAnswer || contentType == creativedb.ContentTypeArticle {
			showNum, err := p.ShowNumKV.Get(ctx, shownumdb.Key{
				ContentType: contentType,
				ContentID:   contentID,
			})
			if err != nil {
				log.Errorf(ctx, "[FillShowNumLogic] content: %s-%d getShowNum fail error:%v", contentType, contentID, err)
				continue
			}
			plutusModel.SetShowNumInfo(ctx, item, showNum)
		}
	}

	return items, nil
}
