package zrecall

import (
	"context"
	"fmt"
	"git.in.zhihu.com/ad-engine/tower/maga/common/recall"
	"unicode"

	"git.in.zhihu.com/data/zlab-go/client"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature/common"
	"git.in.zhihu.com/thrift-go/zrecall_service_thrift"
	"github.com/chenyanchen/db"
	"github.com/gogo/protobuf/proto"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/genericdb"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	zplusUser "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/user"
	user1 "git.in.zhihu.com/pb-go/feature-schema-proto/feature/user"
)

const (
	shortChineseMaxCount = 5
)

// @TYPE: recall
type ZrecallBinaryLogic struct {
	*recall.Logger
	Client         zrecall_service_thrift.ThriftRecallService `inject:"zrecallService"`
	RecallType     zplusItem.RecallType
	RecallTypeInt  int `inject:"recallType"`
	recallNumLabKV db.KV[zplusUser.AbID, int]
	RecallNum      int                               `inject:"RecallNum"`
	LabApolloKey   string                            `option:"LabApolloKey"`
	LabKV          db.KV[string, *client.ZlabClient] `option:"labKV"`
}

func NewBinary(name string, config map[string]string, client zrecall_service_thrift.ThriftRecallService, recallType int, recallNumLabKV db.KV[zplusUser.AbID, int]) *ZrecallBinaryLogic {
	res := &ZrecallBinaryLogic{
		Logger:         recall.NewLogger(name, config),
		recallNumLabKV: recallNumLabKV,
		Client:         client,
		RecallType:     zplusItem.RecallType(recallType),
	}
	res.LogFunc = res.realRecall
	if res.RecallType == zplusItem.RecalltypeUnknown {
		log.Warn(context.Background(), "recall type unknown")
	}

	return res
}

func (r *ZrecallBinaryLogic) InitLogic(name string, config map[string]string) (any, error) {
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

func (r *ZrecallBinaryLogic) realRecall(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) ([]*model.FrameItem, error) {
	items := make([]*model.FrameItem, 0)
	req, err := r.buildRequest(requestCtx.GetBizContext(), requestCtx.GetCommonContext().AbMap())
	if err != nil {
		log.Warnf(ctx, "[ZrecallBinaryLogic] build req err, recallType: %d, err: %+v", r.RecallType, err)
		return items, nil
	}

	bytes, err := r.Client.RecallOnBinaryFeatureSet(ctx, req)
	if err != nil {
		return items, fmt.Errorf("zrecall rpc error: %w,recalltype:%d ", err, r.RecallType)
	}

	recallNum, err := r.recallNumLabKV.Get(ctx, zplusUser.ZplusUser2(user.GetBizUser().Pandora).AbID)
	if err != nil {
		log.Errorf(ctx, "get recallNum from lab error: %s, recallType:%d", err.Error(), r.RecallType)
	}
	items = parseZRecallResponseFromBytes(ctx, requestCtx, bytes, r.RecallType, recallNum)

	return items, nil
}

func (r *ZrecallBinaryLogic) buildRequest(bizContext *modelContext.Context, commonABMap map[string]string) ([]byte, error) {

	queryInfo := zplusContext.ZplusContext2(bizContext.Pandora).Features.QueryInfo
	embedding128 := Float64SliceToFloat32Slice(queryInfo.BertEmbedding128d)
	embedding64 := Float64SliceToFloat32Slice(queryInfo.BertEmbedding64d)
	chinessNum := parseChineseCount(queryInfo.Query)
	lengthType := getParamLengType(chinessNum)
	query := &feature.Query{
		EmbeddingDim_128: &common.Vector{
			Values: embedding128,
		},
		EmbeddingDim_64: &common.Vector{Values: embedding64},
		Query:           queryInfo.Query,
		QueryChineseNum: int64(chinessNum),
		QueryLengthType: lengthType,
	}
	featureSet := &feature.FeatureSet{
		User: &feature.UserInfo{
			Query: query,
			Feed: &user1.FeedUserProfile{
				AbMap: commonABMap,
			},
		},
	}
	return proto.Marshal(featureSet)
}

func parseChineseCount(str string) (count int) {
	for _, char := range str {
		if unicode.Is(unicode.Han, char) {
			count++
		}
	}
	return
}

func getParamLengType(chineseCnt int) string {
	lengType := "short"
	if chineseCnt > shortChineseMaxCount {
		lengType = "long"
	}
	return lengType
}
