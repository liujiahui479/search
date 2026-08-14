package testrecall

import (
	"context"
	"strconv"
	"strings"

	"git.in.zhihu.com/pb-go/zai-proto/ai/content"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelItem "git.in.zhihu.com/ad-engine/tower/maga/model/item"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

type TestRecallLogic struct {
	*model.FrameRecaller
	RecallType    zplusItem.RecallType
	RecallTypeTnt int `inject:"recallType"`
}

func NewTestRecallLogic(name string, config map[string]string, recallType int) *TestRecallLogic {
	recall := &TestRecallLogic{
		FrameRecaller: model.NewFrameRecaller(name, config),
		RecallType:    zplusItem.RecallType(recallType),
	}
	recall.RecallFunc = recall.realRecall
	return recall
}

func (r *TestRecallLogic) InitLogic(name string, config map[string]string) (any, error) {
	r.FrameRecaller = model.NewFrameRecaller(name, config)
	r.RecallFunc = r.realRecall
	r.RecallType = zplusItem.RecallType(r.RecallTypeTnt)
	return r, nil
}

func (r *TestRecallLogic) realRecall(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) ([]*model.FrameItem, error) {
	var items []*model.FrameItem
	header := requestCtx.GetBizContext().Headers
	contentIDType := header["test-content-idtype"]
	if contentIDType == "" {
		return items, nil
	}

	arr := strings.Split(contentIDType, ",")
	contentID, _ := strconv.ParseInt(arr[0], 10, 64)
	contentType := r.switchContentType(arr[1])
	item := &zplusItem.Item{
		DocID: model.FrameUniqueID{
			DocType: contentType,
			Id:      contentID,
		},
		Recall: &zplusItem.RecallSet{
			Types: []zplusItem.RecallType{r.RecallType},
		},
	}

	zagItem := model.NewFrameItemData(requestCtx)
	commonItem := zagItem.GetCommonItem()
	commonItem.SetRecallIndex(int(r.RecallType))
	commonItem.SetRecallGroup(r.RecallType.String())
	commonItem.SetId(&content.DocIdentity{
		DocType: contentType,
		Id:      contentID,
	})

	zagItem.SetBizItem(&modelItem.Item{
		Pandora: item,
	})
	items = append(items, zagItem)
	return items, nil
}

func (r *TestRecallLogic) switchContentType(contentType string) content.DocType_Type {
	typ := content.DocType_Unknown
	switch contentType {
	case "post":
		typ = content.DocType_Article
	case "answer":
		typ = content.DocType_Answer
	case "zvideo":
		typ = content.DocType_ZVideo
	case "pin":
		typ = content.DocType_Pin
	}

	return typ
}
