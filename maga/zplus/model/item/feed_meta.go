package item

import (
	"strconv"

	"git.in.zhihu.com/one-rpc-go/grpc-tag-core/tag_core"
	"git.in.zhihu.com/one-rpc-go/grpc-user_core/user_core"
	"git.in.zhihu.com/one-rpc-go/thrift-content_prod/content_prod_thrift/content"
	"git.in.zhihu.com/one-rpc-go/thrift-video-board/video_board_thrift"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature"
	content2 "git.in.zhihu.com/pb-go/feature-schema-proto/feature/content"
	"git.in.zhihu.com/pb-go/feature-schema-proto/serving"
	"github.com/duke-git/lancet/slice"
)

type TagCore struct {
	TagKey     string
	TagValue   []string
	TagVersion string
}

var (
	AttachmentType_ANSWER int64 = 0
	AttachmentType_ZVIDEO int64 = 1
	AttachmentType_VIDEO  int64 = 2
)

var (
	TAGCORES_CREATOR_VIDEO_LEVEL      = TagCore{TagKey: "creator_video_level"}
	TAGCORES_CONTENT_SUBJECTIVE_LEVEL = TagCore{TagKey: "content_subjective_level"}
	TAGCORES_FIGURE_TYPE_VIDEO        = TagCore{TagKey: "figure_type_video"}
	CREATOR_VIDEO_LEVEL_1             = TagCore{TagKey: "creator_video_level", TagValue: []string{"1"}}
	GENERAL_STORY_UNFINISHED_V2       = TagCore{TagKey: "general_story_unfinished", TagVersion: "2.0"}
	CONTENT_INFORMATION               = TagCore{TagKey: "content_information"}
	CONTENT_SUBJECTIVE_LEVEL_A2345    = TagCore{TagKey: "content_subjective_level", TagValue: []string{"2", "3", "4", "5"}}
	CONTENT_SUBJECTIVE_LEVEL_1        = TagCore{TagKey: "content_subjective_level", TagValue: []string{"1"}}
	VIDEO_SAFETY_UNCOMFORTABLE        = TagCore{TagKey: "video_safety_uncomfortable"}
	VIDEO_SAFETY_SAFE_RISK            = TagCore{TagKey: "video_safety_safe_risk"}
	VIDEO_SAFETY_VULGAR               = TagCore{TagKey: "video_safety_vulgar"}
)

const (
	SPREAD_DISABLE                     = "disable"
	INSTRUCTION_MAP_SPREAD             = "visitor_circulate"
	INSTRUCTION_MAP_SPREAD_COMMERCIAL  = "visitor_circulate_commercial"
	INSTRUCTION_MAP_SPREAD_WITHOUT_DEL = "visitor_circulate_without_del"
)

type FeedMeta struct {
	tagCoreProfile       *tag_core.ObjectProfile
	authorTagCoreProfile *tag_core.ObjectProfile
	authorAiProfile      *user_core.User
	zfeatureInfo         *serving.FeatureInfo
	tags                 map[string][]string
	videoMeta            *video_board_thrift.VideoMeta
	contentMeta          *content.Content
	questionInfo         *QuestionInfo
	contentRegulate      map[string]string
	feedFilterReason     string
	isShowImage          bool

	ctr           float64
	cvr           float64
	bidWeight     float64
	deepCvr       float64
	feedRankInfoB []byte
	creativeMixs  []*content2.CreativeMix
}

func (f *FeedMeta) IsHasVideoDoc() bool {
	if f.zfeatureInfo != nil && f.zfeatureInfo.ContentInfo != nil && f.zfeatureInfo.ContentInfo.Meta != nil {
		return f.zfeatureInfo.ContentInfo.Meta.MediaType == content2.MediaType_VIDEO
	}
	return false
}

func (f *FeedMeta) CreateTime() int64 {
	if f.contentMeta != nil && f.contentMeta.ContentInfo != nil {
		return f.contentMeta.ContentInfo.Published
	}
	return 0
}

func (f *FeedMeta) TagCoreProfile() *tag_core.ObjectProfile {
	return f.tagCoreProfile
}

func (f *FeedMeta) AuthorAiProfile() *user_core.User {
	return f.authorAiProfile
}

func (f *FeedMeta) ZfeatureInfo() *serving.FeatureInfo {
	return f.zfeatureInfo
}

func (f *FeedMeta) AuthorTagCoreProfile() *tag_core.ObjectProfile {
	return f.authorTagCoreProfile
}

func (f *FeedMeta) VideoMeta() *video_board_thrift.VideoMeta {
	return f.videoMeta
}

func (f *FeedMeta) ContentMeta() *content.Content {
	return f.contentMeta
}

func (f *FeedMeta) QuestionInfo() *QuestionInfo {
	return f.questionInfo
}

func (f *FeedMeta) AuthorID() int64 {
	if f.contentMeta != nil && f.contentMeta.ContentInfo != nil {
		return f.contentMeta.ContentInfo.AuthorID
	}
	return 0
}

func (f *FeedMeta) ContentToken() string {
	if f.contentMeta != nil && f.contentMeta.ContentInfo != nil && f.contentMeta.ContentInfo.Detail != nil {
		return f.contentMeta.ContentInfo.Detail.URLToken
	}
	return ""
}

func (f *FeedMeta) Updated() int64 {
	if f.contentMeta != nil && f.contentMeta.ContentInfo != nil {
		return f.contentMeta.ContentInfo.Updated
	}
	return 0
}

func (f *FeedMeta) IsShowImage() bool {
	return f.isShowImage
}

func (f *FeedMeta) ContentRegulate() map[string]string {
	return f.contentRegulate
}

func (f *FeedMeta) FeedFilterReason() string {
	return f.feedFilterReason
}

func (f *FeedMeta) Ctr() float64 {
	return f.ctr
}

func (f *FeedMeta) Cvr() float64 {
	return f.cvr
}

func (f *FeedMeta) BidWeight() float64 {
	return f.bidWeight
}

func (f *FeedMeta) DeepCvr() float64 {
	return f.deepCvr
}

func (f *FeedMeta) FeedRankInfoB() []byte {
	return f.feedRankInfoB
}

func (f *FeedMeta) CreativeMixs() []*content2.CreativeMix {
	return f.creativeMixs
}

func (f *FeedMeta) SetFeedFilterReason(m string) {
	f.feedFilterReason = m
}

func (f *FeedMeta) SetTagCoreProfile(m *tag_core.ObjectProfile) {
	f.tagCoreProfile = m
}

func (f *FeedMeta) SetAuthorAiProfile(m *user_core.User) {
	f.authorAiProfile = m
}

func (f *FeedMeta) SetZfeatureInfo(m *serving.FeatureInfo) {
	f.zfeatureInfo = m
}

func (f *FeedMeta) SetAuthorTagCoreProfile(m *tag_core.ObjectProfile) {
	f.authorTagCoreProfile = m
}

func (f *FeedMeta) SetVideoMeta(m *video_board_thrift.VideoMeta) {
	f.videoMeta = m
}

func (f *FeedMeta) SetContentMeta(m *content.Content) {
	f.contentMeta = m
}

func (f *FeedMeta) SetContentRegulate(m map[string]string) {
	f.contentRegulate = m
}

func (f *FeedMeta) SetIsShowImage(m bool) {
	f.isShowImage = m
}

func (f *FeedMeta) SetCtr(m float64) {
	f.ctr = m
}

func (f *FeedMeta) SetCvr(m float64) {
	f.cvr = m
}

func (f *FeedMeta) SetBidWeight(m float64) {
	f.bidWeight = m
}

func (f *FeedMeta) SetDeepCvr(m float64) {
	f.deepCvr = m
}

func (f *FeedMeta) SetFeedRankInfoB(m []byte) {
	f.feedRankInfoB = m
}

func (f *FeedMeta) SetCreativeMixs(m []*content2.CreativeMix) {
	f.creativeMixs = m
}

func (f *FeedMeta) SetQuestionInfo(m *QuestionInfo) {
	f.questionInfo = m
}

func (f *FeedMeta) CommercialSimilarID() int64 {
	if f.contentMeta == nil || f.contentMeta.ContentInfo == nil {
		return 0
	}

	contentInfo := f.contentMeta.ContentInfo
	switch contentInfo.ContentType {
	case "ANSWER":
		if contentInfo.BizExtDetail != nil && contentInfo.BizExtDetail.AnswerBizExt != nil && contentInfo.BizExtDetail.AnswerBizExt.ExtCommercial != nil {
			return contentInfo.BizExtDetail.AnswerBizExt.ExtCommercial.ContentFreqUid
		}
	case "ARTICLE":
		if contentInfo.BizExtDetail != nil && contentInfo.BizExtDetail.ArticleBizExt != nil && contentInfo.BizExtDetail.ArticleBizExt.ExtCommercial != nil {
			return contentInfo.BizExtDetail.ArticleBizExt.ExtCommercial.ContentFreqUid
		}
	default:
		return 0
	}

	return 0
}

func (f *FeedMeta) Title() string {
	if f.contentMeta != nil && f.contentMeta.ContentInfo != nil {
		return f.contentMeta.ContentInfo.GetTitle()
	}
	return ""
}

func (f *FeedMeta) TextContent() string {
	if f.contentMeta != nil && f.contentMeta.ContentInfo != nil && f.contentMeta.ContentInfo.ContentBody != nil {
		return f.contentMeta.ContentInfo.ContentBody.Body
	}
	return ""
}

func (f *FeedMeta) Description() string {
	if f.isOldZVideoAnswer() {
		return f.TextContent()
	}
	if f.contentMeta != nil && f.contentMeta.ContentInfo != nil && f.contentMeta.ContentInfo.Summary != nil {
		return f.contentMeta.ContentInfo.GetSummary()
	}
	return ""
}

func (f *FeedMeta) SimClusterID() *string {
	if f.contentMeta != nil && f.contentMeta.ContentInfo != nil && f.contentMeta.ContentInfo.ExtInfo != nil {
		return f.contentMeta.ContentInfo.ExtInfo.SimClusterID
	}
	return nil
}

func (f *FeedMeta) Videos() []*content.VideoInfo {
	if f.contentMeta != nil && f.contentMeta.ContentInfo != nil && f.contentMeta.ContentInfo.MediaDetail != nil {
		return f.contentMeta.ContentInfo.MediaDetail.Videos
	}
	return nil
}

func (f *FeedMeta) VideoID() int64 {
	if f.contentMeta != nil && f.contentMeta.ContentInfo != nil && f.contentMeta.ContentInfo.MediaDetail != nil {
		videos := f.contentMeta.ContentInfo.MediaDetail.Videos
		if len(videos) > 0 && videos[0] != nil {
			return videos[0].GetVideoID()
		}
	}
	return 0
}

func (f *FeedMeta) TopicIds() []int32 {
	if f.contentMeta == nil || f.contentMeta.ContentInfo == nil || f.contentMeta.ContentInfo.Detail == nil {
		return []int32{}
	}

	topicInfos := f.ContentMeta().ContentInfo.Detail.TopicInfos
	topicIds := make([]int32, 0, len(topicInfos))
	for _, topicInfo := range topicInfos {
		if topicId, _ := strconv.ParseInt(topicInfo.OutID, 10, 64); topicId > 0 {
			topicIds = append(topicIds, int32(topicId))
		}
	}
	return topicIds
}

func (f *FeedMeta) HasInstructionMap() bool {
	return f.contentRegulate == nil
}

func (f *FeedMeta) SpreadEnable() bool {
	return f.contentRegulate[INSTRUCTION_MAP_SPREAD] == SPREAD_DISABLE
}

func (f *FeedMeta) SpreadEnableCommercial() bool {
	return f.contentRegulate[INSTRUCTION_MAP_SPREAD_COMMERCIAL] == SPREAD_DISABLE
}

func (f *FeedMeta) SpreadEnableWithoutDel() bool {
	return f.contentRegulate[INSTRUCTION_MAP_SPREAD_WITHOUT_DEL] == SPREAD_DISABLE
}

func (f *FeedMeta) isOldZVideoAnswer() bool {
	if f.contentMeta == nil || f.contentMeta.ContentInfo == nil {
		return false
	}

	if f.contentMeta.ContentInfo.ContentType != "ANSWER" {
		return false
	}

	if f.contentMeta.ContentInfo.BizExtDetail != nil &&
		f.contentMeta.ContentInfo.BizExtDetail.AnswerBizExt != nil &&
		f.contentMeta.ContentInfo.BizExtDetail.AnswerBizExt.AnswerAttachment != nil {
		return f.contentMeta.ContentInfo.BizExtDetail.AnswerBizExt.AnswerAttachment.AttachmentType == AttachmentType_ZVIDEO
	}
	return false
}

func (f *FeedMeta) ZfeatureContentInfo() *feature.ContentInfo {
	if f.zfeatureInfo != nil {
		return f.zfeatureInfo.ContentInfo
	}
	return nil
}

func (f *FeedMeta) MediaType() string {
	if f.contentMeta != nil && f.contentMeta.ContentInfo != nil && f.contentMeta.ContentInfo.Detail != nil {
		return f.contentMeta.ContentInfo.Detail.MediaType
	}
	return ""
}

func (f *FeedMeta) ImageSize() int32 {
	if f.contentMeta != nil && f.contentMeta.ContentInfo != nil && f.contentMeta.ContentInfo.MediaDetail != nil {
		return int32(len(f.contentMeta.ContentInfo.MediaDetail.Images))
	}
	return 0
}

func (f *FeedMeta) ParentPlaincontentID() *string {
	if f.contentMeta != nil && f.contentMeta.ContentInfo != nil && f.contentMeta.ContentInfo.ExtInfo != nil {
		return f.contentMeta.ContentInfo.ExtInfo.ParentPlaincontentID
	}
	return nil
}

func (f *FeedMeta) CategoryL1V6Tags() []uint32 {
	if f.ZfeatureInfo() != nil && f.zfeatureInfo.ContentInfo != nil && f.zfeatureInfo.ContentInfo.Ai != nil && f.zfeatureInfo.ContentInfo.Ai.CategoryL1V6 != nil {
		categoryL1V6 := make([]uint32, 0, len(f.zfeatureInfo.ContentInfo.Ai.CategoryL1V6.Item))
		for _, item := range f.zfeatureInfo.ContentInfo.Ai.CategoryL1V6.Item {
			categoryL1V6 = append(categoryL1V6, item.Id)
		}
		return categoryL1V6
	}

	return nil
}

func (f *FeedMeta) IsVideoAnswer() bool {
	return f.IsHasVideoDoc() && f.ParentPlaincontentID() != nil && f.isOldZVideoAnswer()
}

func (f *FeedMeta) GetContentLength() int64 {
	if f.contentMeta != nil && f.contentMeta.ContentInfo != nil && f.contentMeta.ContentInfo.Detail != nil {
		return f.contentMeta.ContentInfo.Detail.GetContentLength()
	}
	return 0
}

func (f *FeedMeta) TagEquals(m *tag_core.ObjectProfile, tagCore TagCore) bool {
	if m == nil {
		return false
	}

	tagsMap := m.Tags
	if len(tagsMap) == 0 {
		return false
	}

	tags := tagsMap[tagCore.TagKey]
	if tags == nil {
		return false
	}

	if len(tags.TagItems) == 0 {
		return false
	}

	if f.tags == nil {
		f.tags = make(map[string][]string, 128)
	}
	cacheKey := tagCore.TagKey + "_" + tagCore.TagVersion
	actual := f.tags[cacheKey]
	writeBack := false
	if len(actual) == 0 {
		writeBack = true
		actual = getTagValues(tags, tagCore.TagVersion)
	}

	ret := len(actual) != 0 && (len(tagCore.TagValue) == 0 || slice.ContainSubSlice(tagCore.TagValue, actual))
	if writeBack {
		f.tags[cacheKey] = actual
	}
	return ret
}

func GetTagValueSingle(m *tag_core.ObjectProfile, tagCore TagCore) string {
	if m == nil || m.Tags == nil {
		return ""
	}
	tagValues := getTagValues(m.Tags[tagCore.TagKey], tagCore.TagVersion)
	if len(tagValues) > 0 {
		return tagValues[0]
	}
	return ""
}

func getTagValues(m *tag_core.Tags, tagVersion string) []string {
	if m == nil || len(m.TagItems) == 0 {
		return nil
	}
	res := make([]string, 0, len(m.TagItems))
	for _, tagItem := range m.TagItems {
		if tagVersion == "" || tagItem.TagVersion == tagVersion {
			res = append(res, getTagItems(tagItem.TagValueInfos)...)
		}
	}
	return res
}

func getTagItems(m []*tag_core.TagValueInfo) []string {
	res := make([]string, 0, len(m))
	for _, tagValueInfo := range m {
		if tagValueInfo != nil && tagValueInfo.GetTagValue() != "" {
			res = append(res, tagValueInfo.GetTagValue())
		}
	}
	return res
}
