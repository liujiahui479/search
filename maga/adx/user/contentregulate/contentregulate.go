package contentregulate

import (
	"context"
	"fmt"
	"strconv"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/go/base/zae"
	"git.in.zhihu.com/one-rpc-go/thrift-content-regulate-core/content_regulate_core_thrift"

	"git.in.zhihu.com/ad-engine/tower/maga/adx/user"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"
)

const (
	sceneCode    = "MODULE_CONTROL"
	subSceneCode = "default"
)

// @TYPE: user
type Regulate struct {
	*user.Logger

	RegulateService content_regulate_core_thrift.ContentRegulateCoreService `inject:"rpc_service"`
}

func (r *Regulate) InitLogic(name string, config map[string]string) (any, error) {
	r.Logger = user.NewLogger(name, config)
	r.LogFunc = r.Regulate
	return r, nil
}

func (r *Regulate) Regulate(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {
	objectInfo := make([]*content_regulate_core_thrift.ObjectInfo, 0)
	contentMeta := requestCtx.GetBizContext().ContentMeta
	if contentMeta.QuestionID > 0 {
		objectInfo = append(objectInfo,
			&content_regulate_core_thrift.ObjectInfo{
				Type:  content_regulate_core_thrift.ContentTypeQuestion,
				OutID: strconv.FormatInt(contentMeta.QuestionID, 10),
			})
	}
	if contentMeta.AnswerID > 0 {
		objectInfo = append(objectInfo,
			&content_regulate_core_thrift.ObjectInfo{
				Type:  content_regulate_core_thrift.ContentTypeAnswer,
				OutID: strconv.FormatInt(contentMeta.AnswerID, 10),
			})
	}
	if contentMeta.ArticleID > 0 {
		objectInfo = append(objectInfo,
			&content_regulate_core_thrift.ObjectInfo{
				Type:  content_regulate_core_thrift.ContentTypeArticle,
				OutID: strconv.FormatInt(contentMeta.ArticleID, 10),
			})
	}
	if len(objectInfo) == 0 {
		contentMeta.IsRegulate = false
		return nil
	}
	memberID := int64(-1)
	if user.MemberId() > 0 {
		memberID = user.MemberId()
	}
	contentMeta.IsRegulate = r.getRegulate(ctx, objectInfo, memberID)
	return nil
}

func (r *Regulate) getRegulate(ctx context.Context, objInfo []*content_regulate_core_thrift.ObjectInfo, memberID int64) bool {
	param := &content_regulate_core_thrift.BatchGetInstructionParam{
		SceneCode:    sceneCode,
		SubSceneCode: typeconv.ToPointer(subSceneCode),
		MemberID:     memberID,
		ObjectInfos:  objInfo,
	}
	res, err := r.RegulateService.BatchGetValidInstruction(ctx, param)
	if res == nil {
		return false
	}
	if err != nil {
		log.Errorf(ctx, "get regulate info failed, err: %v", err)
	}
	for _, info := range res.ContentInstructionInfos {
		if info == nil {
			continue
		}
		_, ok := info.InstructionMap["MODULE_ADVERT"]
		if ok {
			statsd.Increment(fmt.Sprintf("%s.process.req.regulate.%s.%s", zae.Service(), info.GetOutID(), info.GetType()))
			return true
		}
	}
	return false
}
