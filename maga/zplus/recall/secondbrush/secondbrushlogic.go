package secondbrush

import (
	"context"
	"errors"
	"fmt"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/pb-go/zai-proto/ai/content"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelItem "git.in.zhihu.com/ad-engine/tower/maga/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/util/json"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

type SecondBrushRecallLogic struct {
	*model.FrameRecaller

	Rdb redis.Client `inject:"firstBrushCacheRedis"`
}

func New(name string, config map[string]string, rdb redis.Client) *SecondBrushRecallLogic {
	res := &SecondBrushRecallLogic{
		FrameRecaller: model.NewFrameRecaller(name, config),
	}
	res.Rdb = rdb
	res.RecallFunc = res.realRecall
	return res
}

func (r *SecondBrushRecallLogic) InitLogic(name string, config map[string]string) (any, error) {
	r.FrameRecaller = model.NewFrameRecaller(name, config)
	r.RecallFunc = r.realRecall
	return r, nil
}

func (r *SecondBrushRecallLogic) realRecall(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) ([]*model.FrameItem, error) {
	zaRequestID := requestCtx.GetBizContext().Headers[zplusContext.HeaderXZaRequestID]
	if zaRequestID == "" {
		log.Error(ctx, "FirstBrushCacheLogic.process", "zaRequestID is empty")
		return []*model.FrameItem{}, nil
	}

	key := fmt.Sprintf("v2:%s:%d", zaRequestID, user.MemberId())

	bytes, err := r.Rdb.Get(ctx, key).Bytes()
	if errors.Is(err, redis.Nil) {
		return []*model.FrameItem{}, nil
	}
	if err != nil {
		return []*model.FrameItem{}, err
	}
	items := make([]*modelItem.Item, 0)
	err = json.Unmarshal(bytes, &items)
	if err != nil {
		return []*model.FrameItem{}, err
	}

	return r.buildItems(items), nil
}

func (r *SecondBrushRecallLogic) buildItems(bizItems []*modelItem.Item) []*model.FrameItem {
	items := make([]*model.FrameItem, 0, len(bizItems))
	for _, item := range bizItems {
		bizItem := zplusItem.ZplusItem2(item.Pandora)

		bizItem.Recall = &zplusItem.RecallSet{
			Types: []zplusItem.RecallType{zplusItem.RecalltypeSecondbrushes},
		}

		newItem := model.NewFrameBizItemRow()
		newItem.SetBizItem(item)

		commonItem := newItem.GetCommonItem()
		commonItem.SetRecallIndex(int(zplusItem.RecalltypeSecondbrushes))
		commonItem.SetId(&content.DocIdentity{
			DocType: bizItem.DocID.DocType,
			Id:      bizItem.DocID.Id,
		})

		items = append(items, newItem)
	}
	return items
}
