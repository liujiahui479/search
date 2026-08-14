package zrecall

import (
	"context"
	"fmt"
	"git.in.zhihu.com/ad-engine/tower/maga/common/recall"

	"git.in.zhihu.com/data/zlab-go/client"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature/common"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature/query"
	"git.in.zhihu.com/pb-go/feature-schema-proto/serving"
	"git.in.zhihu.com/thrift-go/zrecall_service_thrift"
	"github.com/chenyanchen/db"
	"github.com/gogo/protobuf/proto"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelItem "git.in.zhihu.com/ad-engine/tower/maga/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/genericdb"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	zplusUser "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/user"
	user1 "git.in.zhihu.com/pb-go/feature-schema-proto/feature/user"

	content1 "git.in.zhihu.com/pb-go/feature-schema-proto/feature/content"
)

// @TYPE: recall
type ZrecallLogic struct {
	*recall.Logger
	Client         zrecall_service_thrift.ThriftRecallService `inject:"zrecallService"`
	RecallType     zplusItem.RecallType
	RecallTypeInt  int `inject:"recallType"`
	recallNumLabKV db.KV[zplusUser.AbID, int]
	RecallNum      int                               `inject:"RecallNum"`
	LabApolloKey   string                            `option:"LabApolloKey"`
	LabKV          db.KV[string, *client.ZlabClient] `option:"labKV"`
}

func New(name string, config map[string]string, client zrecall_service_thrift.ThriftRecallService, tye int, recallNumLabKV db.KV[zplusUser.AbID, int]) *ZrecallLogic {
	res := &ZrecallLogic{
		Logger:         recall.NewLogger(name, config),
		recallNumLabKV: recallNumLabKV,
		Client:         client,
		RecallType:     zplusItem.RecallType(tye),
	}
	res.LogFunc = res.realRecall
	if res.RecallType == zplusItem.RecalltypeUnknown {
		log.Warn(context.Background(), "recall type unknown")
	}
	return res
}

func (r *ZrecallLogic) InitLogic(name string, config map[string]string) (any, error) {
	r.Logger = recall.NewLogger(name, config)
	r.LogFunc = r.realRecall
	r.RecallType = zplusItem.RecallType(r.RecallTypeInt)
	if r.RecallType == zplusItem.RecalltypeUnknown {
		log.Warn(context.Background(), "recall type unknown")
	}

	if r.LabApolloKey != "" {
		r.recallNumLabKV = genericdb.NewAbParamKV[int](r.LabApolloKey, r.LabKV)
	} else {
		r.recallNumLabKV = genericdb.NewMockAbParamKV[int](r.RecallNum)
	}

	return r, nil
}

func (r *ZrecallLogic) realRecall(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) ([]*model.FrameItem, error) {
	items := make([]*model.FrameItem, 0)
	req := r.buildRequest(requestCtx, user)
	res, err := r.Client.Recall(ctx, req)
	if err != nil {
		return items, fmt.Errorf("zrecall rpc error: %w,recalltype:%d ", err, r.RecallType)
	}

	recallNum, err := r.recallNumLabKV.Get(ctx, zplusUser.ZplusUser2(user.GetBizUser().Pandora).AbID)
	if err != nil {
		log.Errorf(ctx, "get recallNum from lab error: %s, recallType:%d", err.Error(), r.RecallType)
	}

	items = parseZRecallResponseFromBytes(ctx, requestCtx, res, r.RecallType, recallNum)

	return items, nil
}

func (r *ZrecallLogic) buildRequest(requestCtx *model.FrameRequestContext, user *model.FrameUser) []byte {
	bizContext := zplusContext.ZplusContext2(requestCtx.GetBizContext().Pandora)
	if !bizContext.Features.QueryInfo.UnmarshalQueryInfoSuccess {
		return nil
	}
	req := &serving.RecallRequest{
		LogLevel: 1,
		UserId:   user.MemberId(),
		RequestContent: &feature.ContentInfo{
			Query: &query.QueryInfo{
				QueryProfile: bizContext.Features.QueryInfo.QueryProfile,
				Query:        bizContext.Features.QueryInfo.QueryTerm,
			},
			ZplusSearchContent: &content1.ZplusSearch{
				Content: &content1.ZplusSearchItem{
					Vector_64D: &common.Vector{
						Values: Float64SliceToFloat32Slice(bizContext.Features.QueryInfo.BertEmbedding64d),
					},
					Vector_128D: &common.Vector{
						Values: Float64SliceToFloat32Slice(bizContext.Features.QueryInfo.BertEmbedding128d),
					},
				},
			},
			Meta: &content1.ContentMeta{
				Title: bizContext.Features.QueryInfo.Query,
			},
		},
		UserInfo: &feature.UserInfo{
			Feed: &user1.FeedUserProfile{
				AbMap: requestCtx.GetCommonContext().AbMap(),
			},
		},
	}
	if r.RecallType == zplusItem.RecalltypePhrase || r.RecallType == zplusItem.RecalltypeAccurate {
		req.RequestContent.Query.Query = bizContext.Features.QueryInfo.QueryTerm
	}
	btsReq, err := proto.Marshal(req)
	if err != nil {
		return []byte{}
	}
	return btsReq
}

func parseZRecallResponseFromBytes(ctx context.Context, requestCtx *model.FrameRequestContext, bytes []byte, recallType zplusItem.RecallType, recallNum int) []*model.FrameItem {
	zrecallRes := &serving.RecallResponse{}
	if err := proto.Unmarshal(bytes, zrecallRes); err != nil {
		log.Info(ctx, "zrecall response unmarshal fail")
		return nil
	}
	return parseZRecallResponse(ctx, requestCtx, zrecallRes, recallType, int32(recallNum))
}

func parseZRecallResponse(ctx context.Context, requestCtx *model.FrameRequestContext, zrecallRes *serving.RecallResponse, recallType zplusItem.RecallType, recallNum int32) []*model.FrameItem {
	itemList := make([]*model.FrameItem, 0, itemSliceInitNum)
	mContents := make(map[model.FrameUniqueID]struct{}, itemSliceInitNum)
	for _, result := range zrecallRes.GetRecallerResult() {
		items := result.GetItem()
		for _, item := range items {
			docID := item.GetId()
			uniqueID := model.FrameUniqueID{
				DocType: docID.GetDocType(),
				Id:      docID.GetId(),
			}
			if _, ok := mContents[uniqueID]; ok {
				continue
			}

			zagItem := model.NewFrameItemData(requestCtx)
			commonItem := zagItem.GetCommonItem()
			commonItem.SetRecallIndex(int(recallType))
			commonItem.SetRecallGroup(recallType.String())
			commonItem.SetId(docID)

			bizItem := &zplusItem.Item{
				DocID: uniqueID,
				Recall: &zplusItem.RecallSet{
					Types: []zplusItem.RecallType{recallType},
				},
			}
			zagItem.SetBizItem(&modelItem.Item{
				Pandora: bizItem,
			})
			itemList = append(itemList, zagItem)
			mContents[uniqueID] = struct{}{}
		}
	}

	if recallNum != 0 && len(itemList) > int(recallNum) {
		return itemList[0:recallNum]
	}
	return itemList
}

const StatsdReacllRPCFailCnt = "zplus-engine.framework.recall.rpc.%s.fail.count"

const itemSliceInitNum = 512

func Float64SliceToFloat32Slice(in []float64) []float32 {
	out := make([]float32, 0, len(in))
	for _, v := range in {
		out = append(out, float32(v))
	}
	return out
}
