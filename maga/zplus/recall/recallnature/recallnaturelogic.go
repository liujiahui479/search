package recallnature

import (
	"context"
	"git.in.zhihu.com/ad-engine/tower/maga/common/recall"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelItem "git.in.zhihu.com/ad-engine/tower/maga/model/item"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

// @TYPE: recall
type RecallNatureLogic struct {
	*recall.Logger
}

func NewRecallNatureLogic(name string, config map[string]string) *RecallNatureLogic {
	res := &RecallNatureLogic{
		Logger: recall.NewLogger(name, config),
	}

	res.LogFunc = res.realRecall
	return res
}

func (r *RecallNatureLogic) InitLogic(name string, config map[string]string) (any, error) {
	r.Logger = recall.NewLogger(name, config)
	r.LogFunc = r.realRecall
	return r, nil
}

func (r *RecallNatureLogic) realRecall(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) ([]*model.FrameItem, error) {

	recallType := zplusItem.RecalltypeAllrecall
	contents := zplusContext.ZplusContext2(requestCtx.GetBizContext().Pandora).NatureRecall.Contents

	items := make([]*model.FrameItem, 0, len(contents))

	for _, content := range contents {
		uniqueID := model.FrameUniqueID{
			DocType: content.DocID.DocType,
			Id:      content.DocID.Id,
		}
		zagItem := model.NewFrameItemData(requestCtx)
		commonItem := zagItem.GetCommonItem()
		commonItem.SetRecallIndex(int(recallType))
		commonItem.SetRecallGroup(recallType.String())
		commonItem.SetId(content.DocID)

		bizItem := &zplusItem.Item{
			DocID: uniqueID,
			Recall: &zplusItem.RecallSet{
				Types: []zplusItem.RecallType{recallType},
			},
		}
		zagItem.SetBizItem(&modelItem.Item{
			Pandora: bizItem,
		})
		items = append(items, zagItem)
	}
	return items, nil
}
