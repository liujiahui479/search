package contentmeta

import (
	"context"
	"strconv"

	tagcoregrpc "git.in.zhihu.com/one-rpc-go/grpc-tag-core/tag_core"
	content_thrift "git.in.zhihu.com/one-rpc-go/thrift-content_prod/content_prod_thrift/content"
	memberrelation "git.in.zhihu.com/one-rpc-go/thrift-member_thrift/member_thrift/relation"
	video_board_thrift "git.in.zhihu.com/one-rpc-go/thrift-video-board/video_board_thrift"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

const (
	feedFilterAuthorTagGroupCode = "feed_root_author"
	feedFilterAuthorTagSceneCode = "index_recom"
)

// @TYPE: feature_builder
type FeedFilterV2ContentMeta struct {
	ContentProdBatchKV db.BatchKV[model.FrameUniqueID, *content_thrift.ContentWrapper] `inject:"contentProdBatchKV"`
}

func (l *FeedFilterV2ContentMeta) ProcessMapping(ctx context.Context, _ *model.FrameRequestContext, _ *model.FrameUser, items []*model.FrameItem) error {
	keys := l.collectContentKeys(items)
	res, err := l.ContentProdBatchKV.Get(ctx, keys)
	if err != nil {
		return err
	}

	for _, item := range items {
		bizItem := zplusItem.ZplusItem3(item)
		if bizItem == nil {
			continue
		}
		meta := bizItem.GetContent().GetMeta()
		if wrapper := res[bizItem.DocID]; wrapper != nil {
			meta.SetContentMeta(wrapper.Content)
		}
		if bizItem.GetContent().FeatureInfo != nil {
			meta.SetZfeatureInfo(bizItem.GetContent().FeatureInfo)
		}
	}
	return nil
}

func (l *FeedFilterV2ContentMeta) collectContentKeys(items []*model.FrameItem) []model.FrameUniqueID {
	keys := make([]model.FrameUniqueID, 0, len(items))
	seen := make(map[model.FrameUniqueID]struct{}, len(items))
	for _, item := range items {
		docID := zplusItem.ZplusItem3(item).DocID
		if _, ok := seen[docID]; ok {
			continue
		}
		seen[docID] = struct{}{}
		keys = append(keys, docID)
	}
	return keys
}

// @TYPE: feature_builder
type FeedFilterV2QuestionInfo struct {
	ContentProdBatchKV db.BatchKV[model.FrameUniqueID, *content_thrift.ContentWrapper] `inject:"contentProdBatchKV"`
}

func (l *FeedFilterV2QuestionInfo) ProcessMapping(ctx context.Context, _ *model.FrameRequestContext, _ *model.FrameUser, items []*model.FrameItem) error {
	keys := l.collectQuestionKeys(items)
	res, err := l.ContentProdBatchKV.Get(ctx, keys)
	if err != nil {
		return err
	}

	for _, item := range items {
		bizItem := zplusItem.ZplusItem3(item)
		if bizItem == nil || bizItem.GetContent().ParentID == 0 {
			continue
		}
		wrapper := res[model.FrameUniqueID{Id: bizItem.GetContent().ParentID, DocType: model.FrameDocTypeQuestion}]
		if wrapper == nil || wrapper.Content == nil || wrapper.Content.ContentInfo == nil {
			continue
		}
		bizItem.GetContent().GetMeta().SetQuestionInfo(l.buildQuestionInfo(wrapper.Content.ContentInfo, wrapper.Content.ContentStatistics))
	}
	return nil
}

func (l *FeedFilterV2QuestionInfo) collectQuestionKeys(items []*model.FrameItem) []model.FrameUniqueID {
	keys := make([]model.FrameUniqueID, 0, len(items))
	seen := make(map[int64]struct{}, len(items))
	for _, item := range items {
		parentID := zplusItem.ZplusItem3(item).GetContent().ParentID
		if parentID == 0 {
			continue
		}
		if _, ok := seen[parentID]; ok {
			continue
		}
		seen[parentID] = struct{}{}
		keys = append(keys, model.FrameUniqueID{Id: parentID, DocType: model.FrameDocTypeQuestion})
	}
	return keys
}

func (l *FeedFilterV2QuestionInfo) buildQuestionInfo(contentInfo *content_thrift.ContentInfo, contentStatistics *content_thrift.ContentStatistics) *zplusItem.QuestionInfo {
	questionInfo := &zplusItem.QuestionInfo{}
	outID, _ := strconv.ParseInt(contentInfo.OutID, 10, 64)
	questionInfo.SetId(outID)
	questionInfo.SetMemberID(contentInfo.AuthorID)
	questionInfo.SetCreatedAt(contentInfo.Published)
	questionInfo.SetUpdatedAt(contentInfo.Updated)
	questionInfo.SetIsAnonymous(contentInfo.IsAnonymous)
	questionInfo.SetTitle(contentInfo.GetTitle())
	if contentInfo.IsSetExtInfo() {
		questionInfo.SetIsCommercial(contentInfo.GetExtInfo().GetSubtype() == "commercial")
	}
	if contentInfo.IsSetDetail() {
		urlToken, _ := strconv.ParseInt(contentInfo.Detail.URLToken, 10, 64)
		questionInfo.SetUrlToken(urlToken)
		questionInfo.SetDetailLength(int(contentInfo.Detail.GetContentLength()))
		if len(contentInfo.Detail.TopicInfos) > 0 {
			topicIDs := make([]int32, 0, len(contentInfo.Detail.TopicInfos))
			for _, topicInfo := range contentInfo.Detail.TopicInfos {
				tmp, _ := strconv.ParseInt(topicInfo.OutID, 10, 64)
				if tmp > 0 {
					topicIDs = append(topicIDs, int32(tmp))
				}
			}
			questionInfo.SetTopicIds(topicIDs)
		}
	}
	if contentInfo.IsSetContentBody() {
		questionInfo.SetDetail(contentInfo.ContentBody.Body)
	}
	questionInfo.SetIsNormal(true)
	if contentInfo.IsSetContentMarks() {
		isMuted, isNormal := false, true
		for _, muted := range contentInfo.ContentMarks {
			if muted.MarkType == "MUTE" {
				isMuted = true
			}
			if muted.MarkType == "ABNORMAL" {
				isNormal = false
			}
		}
		questionInfo.SetIsMuted(isMuted)
		questionInfo.SetIsNormal(isNormal)
	}
	if contentStatistics != nil {
		questionInfo.SetFollowerCount(contentStatistics.QuestionFollowerCount)
		questionInfo.SetAnswerCount(contentStatistics.QuestionAnswerCount)
		questionInfo.SetCommentCount(contentStatistics.CommentCount)
	}
	return questionInfo
}

// @TYPE: feature_builder
type FeedFilterV2ContentTag struct {
	ContentTagBatchKV db.BatchKV[model.FrameUniqueID, *tagcoregrpc.ObjectProfile] `inject:"contentTagBatchKV"`
}

func (l *FeedFilterV2ContentTag) ProcessMapping(ctx context.Context, _ *model.FrameRequestContext, _ *model.FrameUser, items []*model.FrameItem) error {
	keys := l.collectContentKeys(items)
	res, err := l.ContentTagBatchKV.Get(ctx, keys)
	if err != nil {
		return err
	}
	for _, item := range items {
		bizItem := zplusItem.ZplusItem3(item)
		if bizItem == nil {
			continue
		}
		profile := res[bizItem.DocID]
		bizItem.GetContent().TagProfile = profile
		bizItem.GetContent().GetMeta().SetTagCoreProfile(profile)
	}
	return nil
}

func (l *FeedFilterV2ContentTag) collectContentKeys(items []*model.FrameItem) []model.FrameUniqueID {
	keys := make([]model.FrameUniqueID, 0, len(items))
	seen := make(map[model.FrameUniqueID]struct{}, len(items))
	for _, item := range items {
		docID := zplusItem.ZplusItem3(item).DocID
		if _, ok := seen[docID]; ok {
			continue
		}
		seen[docID] = struct{}{}
		keys = append(keys, docID)
	}
	return keys
}

// @TYPE: feature_builder
type FeedFilterV2AuthorTag struct {
	TagCoreService tagcoregrpc.TagServiceClient `inject:"tag-core"`
}

func (l *FeedFilterV2AuthorTag) ProcessMapping(ctx context.Context, _ *model.FrameRequestContext, _ *model.FrameUser, items []*model.FrameItem) error {
	authorIDs := l.collectAuthorIDs(items)
	if len(authorIDs) == 0 {
		return nil
	}
	resp, err := l.TagCoreService.BatchGetTag(ctx, l.buildAuthorTagRequest(authorIDs))
	if err != nil {
		return err
	}
	profiles := l.buildAuthorProfileMap(resp)
	for _, item := range items {
		bizItem := zplusItem.ZplusItem3(item)
		if bizItem == nil {
			continue
		}
		bizItem.GetContent().GetMeta().SetAuthorTagCoreProfile(profiles[bizItem.GetContent().GetMeta().AuthorID()])
	}
	return nil
}

func (l *FeedFilterV2AuthorTag) collectAuthorIDs(items []*model.FrameItem) []int64 {
	authorIDs := make([]int64, 0, len(items))
	seen := make(map[int64]struct{}, len(items))
	for _, item := range items {
		authorID := zplusItem.ZplusItem3(item).GetContent().GetMeta().AuthorID()
		if authorID == 0 {
			continue
		}
		if _, ok := seen[authorID]; ok {
			continue
		}
		seen[authorID] = struct{}{}
		authorIDs = append(authorIDs, authorID)
	}
	return authorIDs
}

func (l *FeedFilterV2AuthorTag) buildAuthorTagRequest(authorIDs []int64) *tagcoregrpc.BatchGetTagRequest {
	objParams := make([]*tagcoregrpc.ObjParams, 0, len(authorIDs))
	for _, id := range authorIDs {
		objParams = append(objParams, &tagcoregrpc.ObjParams{
			ObjID:   strconv.FormatInt(id, 10),
			ObjType: tagcoregrpc.ObjType_User,
		})
	}
	return &tagcoregrpc.BatchGetTagRequest{
		ObjParams:    objParams,
		AppGroupCode: feedFilterAuthorTagGroupCode,
		SceneCode:    feedFilterAuthorTagSceneCode,
	}
}

func (l *FeedFilterV2AuthorTag) buildAuthorProfileMap(resp *tagcoregrpc.ObjectProfiles) map[int64]*tagcoregrpc.ObjectProfile {
	res := make(map[int64]*tagcoregrpc.ObjectProfile)
	if resp == nil {
		return res
	}
	for _, profile := range resp.GetProfile() {
		if profile == nil || profile.ObjIdentity == nil {
			continue
		}
		res[profile.ObjIdentity.Id] = profile
	}
	return res
}

// @TYPE: feature_builder
type FeedFilterV2VideoMeta struct {
	VideoBoardService video_board_thrift.VideoBoardService `inject:"videoBoardService"`
}

func (l *FeedFilterV2VideoMeta) ProcessMapping(ctx context.Context, _ *model.FrameRequestContext, _ *model.FrameUser, items []*model.FrameItem) error {
	videoIDs := l.collectVideoIDs(items)
	if len(videoIDs) == 0 {
		return nil
	}
	resp, err := l.VideoBoardService.BatchGetVideo(ctx, l.buildVideoRequest(videoIDs))
	if err != nil {
		return err
	}
	for _, item := range items {
		meta := zplusItem.ZplusItem3(item).GetContent().GetMeta()
		videoID := meta.VideoID()
		if videoID == 0 {
			continue
		}
		meta.SetVideoMeta(resp[videoID])
	}
	return nil
}

func (l *FeedFilterV2VideoMeta) collectVideoIDs(items []*model.FrameItem) []int64 {
	videoIDs := make([]int64, 0, len(items))
	seen := make(map[int64]struct{}, len(items))
	for _, item := range items {
		videoID := zplusItem.ZplusItem3(item).GetContent().GetMeta().VideoID()
		if videoID == 0 {
			continue
		}
		if _, ok := seen[videoID]; ok {
			continue
		}
		seen[videoID] = struct{}{}
		videoIDs = append(videoIDs, videoID)
	}
	return videoIDs
}

func (l *FeedFilterV2VideoMeta) buildVideoRequest(videoIDs []int64) *video_board_thrift.BatchGetVideoParam {
	param := video_board_thrift.NewBatchGetVideoParam()
	param.Ids = videoIDs
	param.PlayMediaFormat = "mp4"
	param.Context = &video_board_thrift.Context{
		InvokeSource: video_board_thrift.InvokeSource_AD_BIDDING_OB,
	}
	param.WithFields = &[]string{
		video_board_thrift.PlayMediaField,
		video_board_thrift.VideoMediaField,
	}
	return param
}

// @TYPE: feature_builder
type FeedFilterV2BlockAuthor struct {
	RelationService memberrelation.RelationService `inject:"memberRelationService"`
}

func (l *FeedFilterV2BlockAuthor) ProcessMapping(ctx context.Context, _ *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	if user == nil || user.MemberId() == 0 || len(items) == 0 {
		return nil
	}
	authorIDs := make([]int64, 0, len(items))
	for _, item := range items {
		authorIDs = append(authorIDs, zplusItem.ZplusItem3(item).GetContent().GetMeta().AuthorID())
	}
	resp, err := l.RelationService.MIsBlocking(ctx, user.MemberId(), authorIDs)
	if err != nil {
		return err
	}
	if len(resp) != len(items) {
		return nil
	}
	for i, item := range items {
		bizItem := zplusItem.ZplusItem3(item)
		if bizItem == nil {
			continue
		}
		if bizItem.Business == nil {
			bizItem.Business = &zplusItem.BusinessData{}
		}
		bizItem.Business.IsBlockedAuthor = resp[i]
	}
	return nil
}
