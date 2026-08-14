package loadqueue

import (
	"context"
	"fmt"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
	zplusUser "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/user"
	"git.in.zhihu.com/pb-go/zai-proto/ai/content"
)

type LoadQueueFetcher struct {
	*model.FrameUserLogic
}

func (f *LoadQueueFetcher) InitLogic(name string, config map[string]string) (any, error) {
	f.FrameUserLogic = model.NewFrameUserLogic(name, config)
	f.UserFunc = f.fetch
	return f, nil
}

func (f *LoadQueueFetcher) fetch(_ context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {
	bizCtx := zplusContext.ZplusContext2(requestCtx.GetBizContext().Pandora)
	loadedQueue := bizCtx.LoadedQueue
	if len(loadedQueue) == 0 {
		return nil
	}

	loadedQueueMap := make(map[string]int, len(loadedQueue))
	recent220Content := make(map[string]struct{}, len(loadedQueue))

	for idx, item := range loadedQueue {
		if item == nil || item.DocID == nil {
			continue
		}
		key := contentKey(item.DocID.DocType, item.DocID.Id)
		loadedQueueMap[key] = idx
		recent220Content[key] = struct{}{}
	}

	bizUser := zplusUser.ZplusUser2(user.GetBizUser().Pandora)
	if bizUser.HistoryData == nil {
		bizUser.HistoryData = &zplusUser.HistoryData{}
	}
	bizUser.HistoryData.LoadedQueue = &zplusUser.LoadedQueueInfo{
		LoadedQueueMap:       loadedQueueMap,
		Recent220PageContent: recent220Content,
	}
	return nil
}

func contentKey(docType content.DocType_Type, contentID int64) string {
	return fmt.Sprintf("%s:%d", docTypeString(docType), contentID)
}

func docTypeString(docType content.DocType_Type) string {
	switch docType {
	case content.DocType_Answer:
		return "ANSWER"
	case content.DocType_Article:
		return "POST"
	case content.DocType_ZVideo:
		return "ZVIDEO"
	case content.DocType_Pin:
		return "PIN"
	case content.DocType_Question:
		return "QUESTION"
	default:
		return "UNKNOWN"
	}
}
