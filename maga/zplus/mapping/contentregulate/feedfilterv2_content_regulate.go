package contentregulate

import (
	"context"
	"strconv"

	"git.in.zhihu.com/one-rpc-go/thrift-content-regulate-core/content_regulate_core_thrift"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

// @TYPE: feature_builder
type FeedFilterV2ContentRegulate struct {
	RegulateService content_regulate_core_thrift.ContentRegulateCoreService `inject:"contentRegulateCoreService"`
}

func (l *FeedFilterV2ContentRegulate) ProcessMapping(ctx context.Context, _ *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	req, itemMap := l.buildRegulateRequest(user, items)
	for _, item := range items {
		zplusItem.ZplusItem3(item).GetContent().GetMeta().SetContentRegulate(map[string]string{})
	}
	if req == nil || len(req.ObjectInfos) == 0 {
		return nil
	}
	resp, err := l.RegulateService.BatchGetValidInstruction(ctx, req)
	if err != nil {
		return err
	}
	if resp == nil {
		return nil
	}
	for _, info := range resp.ContentInstructionInfos {
		if info == nil {
			continue
		}
		if item := itemMap[l.regulateKey(info.GetType(), info.GetOutID())]; item != nil {
			zplusItem.ZplusItem3(item).GetContent().GetMeta().SetContentRegulate(info.InstructionMap)
		}
	}
	return nil
}

func (l *FeedFilterV2ContentRegulate) buildRegulateRequest(user *model.FrameUser, items []*model.FrameItem) (*content_regulate_core_thrift.BatchGetInstructionParam, map[string]*model.FrameItem) {
	objectInfos := make([]*content_regulate_core_thrift.ObjectInfo, 0, len(items))
	itemMap := make(map[string]*model.FrameItem, len(items))
	memberID := int64(-1)
	if user != nil && user.MemberId() > 0 {
		memberID = user.MemberId()
	}
	for _, item := range items {
		docID := zplusItem.ZplusItem3(item).DocID
		objectType, ok := l.regulateType(docID.DocType)
		if !ok {
			continue
		}
		outID := strconv.FormatInt(docID.Id, 10)
		objectInfos = append(objectInfos, &content_regulate_core_thrift.ObjectInfo{
			Type:  objectType,
			OutID: outID,
		})
		itemMap[l.regulateKey(objectType, outID)] = item
	}
	if len(objectInfos) == 0 {
		return nil, itemMap
	}
	return &content_regulate_core_thrift.BatchGetInstructionParam{
		SceneCode:    "MODULE_CONTROL",
		SubSceneCode: l.subSceneCode(),
		MemberID:     memberID,
		ObjectInfos:  objectInfos,
	}, itemMap
}

func (l *FeedFilterV2ContentRegulate) regulateType(docType model.FrameDocType) (string, bool) {
	switch docType {
	case model.FrameDocTypeQuestion:
		return content_regulate_core_thrift.ContentTypeQuestion, true
	case model.FrameDocTypeAnswer:
		return content_regulate_core_thrift.ContentTypeAnswer, true
	case model.FrameDocTypeArticle:
		return content_regulate_core_thrift.ContentTypeArticle, true
	case model.FrameDocTypeZVideo:
		return content_regulate_core_thrift.ContentTypeZVideo, true
	case model.FrameDocTypePin:
		return content_regulate_core_thrift.ContentTypePin, true
	default:
		return "", false
	}
}

func (l *FeedFilterV2ContentRegulate) regulateKey(contentType string, outID string) string {
	return contentType + ":" + outID
}

func (l *FeedFilterV2ContentRegulate) subSceneCode() *string {
	subSceneCode := "default"
	return &subSceneCode
}
