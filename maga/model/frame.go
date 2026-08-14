package model

import (
	"git.in.zhihu.com/ad-engine/tower/maga/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/model/user"

	"git.in.zhihu.com/pb-go/zai-proto/ai/content"
	"git.in.zhihu.com/zrec/zrec-framework/pkg/common_biz/logics/common"
	"git.in.zhihu.com/zrec/zrec-framework/pkg/common_biz/logics/merge"
	"git.in.zhihu.com/zrec/zrec-framework/pkg/common_biz/logics/preparer"
	"git.in.zhihu.com/zrec/zrec-framework/pkg/common_biz/logics/recall"
	"git.in.zhihu.com/zrec/zrec-framework/pkg/core/data_frame"
	"git.in.zhihu.com/zrec/zrec-framework/pkg/core/data_frame/consts"
	"git.in.zhihu.com/zrec/zrec-framework/pkg/core/data_frame/dms"
	"git.in.zhihu.com/zrec/zrec-framework/pkg/core/logics/framework"
)

const (
	FrameGraphNameKey = consts.GraphName_key
	FrameUserKey      = consts.User_key
)

type FrameUniqueID = data_frame.UniqueId
type FrameDocType = content.DocType_Type

const (
	FrameDocTypeUnknown  = content.DocType_Unknown
	FrameDocTypeQuestion = content.DocType_Question
	FrameDocTypeAnswer   = content.DocType_Answer
	FrameDocTypeArticle  = content.DocType_Article
	FrameDocTypeZVideo   = content.DocType_ZVideo
	FrameDocTypePin      = content.DocType_Pin
)

type FrameRequestContext = data_frame.RequestContext[context.Context, user.User, item.Item]
type FrameUser = data_frame.UserData[user.User]
type FrameItem = data_frame.ItemData[item.Item]

var NewFrameRequestContext = data_frame.NewRequestContext[context.Context, user.User, item.Item]
var NewFrameUserData = data_frame.NewUserData[user.User]
var NewFrameItemData = data_frame.NewItemData[context.Context, user.User, item.Item]
var NewFrameBizItemRow = data_frame.NewBizItemRow[item.Item]
var NewFrameBizItemRowWithFieldCap = data_frame.NewBizItemRowWithFieldCap[item.Item]
var FrameDefaultFieldCap = &dms.FieldCap{}

type FrameworkContext = data_frame.FrameworkContext[context.Context, user.User, item.Item]

var NewFrameworkContext = data_frame.NewFrameworkContext[context.Context, user.User, item.Item]

type FrameRecaller = recall.DefaultRecaller[context.Context, user.User, item.Item]

var NewFrameRecaller = recall.NewDefaultRecaller[context.Context, user.User, item.Item]

type FrameUserLogic = framework.UserLogic[context.Context, user.User, item.Item]

var NewFrameUserLogic = framework.NewUserLogic[context.Context, user.User, item.Item]

type FrameFilterLogic = framework.FilterLogic[context.Context, user.User, item.Item]

var NewFrameFilterLogic = framework.NewFilterLogic[context.Context, user.User, item.Item]

type FrameMappingLogic = framework.MappingLogic[context.Context, user.User, item.Item]

var NewFrameMappingLogic = framework.NewMappingLogic[context.Context, user.User, item.Item]

type FramePreparerLogic = preparer.PreparerLogic[context.Context, user.User, item.Item, bool]

var NewFramePreparerLogic = preparer.NewPreparerLogic[context.Context, user.User, item.Item, bool]

type FrameReduceLogic = framework.ReduceLogic[context.Context, user.User, item.Item]

var NewFrameReduceLogic = framework.NewReduceLogic[context.Context, user.User, item.Item]

type FrameSplitLogic = framework.SplitLogic[context.Context, user.User, item.Item]

var NewFrameSplitLogic = framework.NewSplitLogic[context.Context, user.User, item.Item]

type FrameABPreparerLogic = common.AbPreparerLogic[context.Context, user.User, item.Item]

var NewFrameABPreparerLogic = common.NewAbPreparerLogic[context.Context, user.User, item.Item]

type FrameABInitLogic = common.AbInitLogic[context.Context, user.User, item.Item]

var NewFrameABInitLogic = common.NewAbInitLogic[context.Context, user.User, item.Item]

type FrameConsumeLogic = framework.ConsumeLogic[context.Context, user.User, item.Item]

var NewFrameConsumeLogic = framework.NewConsumeLogic[context.Context, user.User, item.Item]

type FrameSortLogic = framework.SortLogic[context.Context, user.User, item.Item]

var NewFrameSortLogic = framework.NewSortLogic[context.Context, user.User, item.Item]

type FrameMergeLogic = merge.MergeLogic[context.Context, user.User, item.Item]

var NewFrameMergeLogic = merge.NewMergeLogic[context.Context, user.User, item.Item]

type FrameGetListLogic = framework.GetListLogic[context.Context, user.User, item.Item]

var FrameNewGetListLogic = framework.NeGetListLogic[context.Context, user.User, item.Item]

type ContextCtxKeyType string
type UserCtxKeyType string
type ItemsCtxKeyType string

type ItemsMapValueType map[int64]*item.Item

var ContextCtxKey ContextCtxKeyType = "context_ctx_key"
var UserCtxKey UserCtxKeyType = "user_ctx_key"
var ItemsCtxKey ItemsCtxKeyType = "items_ctx_key"
