package logger

import (
	"context"
	"math"
	"math/rand"
	"sort"
	"time"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature/content"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature/query"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/featuresetdb"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/mapping"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	zplusUser "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/user"
)

type FeatureLogger struct {
	*mapping.Paginator

	SamplingRate float64 `inject:"rate"`

	MaxLogs int `inject:"max"`

	FeatureSetKV db.KV[featuresetdb.Key, *feature.FeatureSet] `inject:"featureSetKV"`
}

func (l *FeatureLogger) InitLogic(name string, config map[string]string) (any, error) {
	l.Paginator = mapping.NewPaginator(name, config)
	l.Func = l.bizMapping
	return l, nil
}

func NewFeatureLogger(name string, config map[string]string, featureSetKV db.KV[featuresetdb.Key, *feature.FeatureSet], maxLogs int, samplingRate float64) *FeatureLogger {
	l := &FeatureLogger{
		Paginator:    mapping.NewPaginator(name, config),
		FeatureSetKV: featureSetKV,
		MaxLogs:      maxLogs,
		SamplingRate: samplingRate,
	}

	l.Func = l.bizMapping
	return l
}

func (l *FeatureLogger) bizMapping(_ context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if rand.Float64() > l.SamplingRate {
		return items, nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	itemsCopy := make([]*model.FrameItem, len(items))
	copy(itemsCopy, items)

	sampleItems := l.sampleTopItems(itemsCopy)

	bizContext := zplusContext.ZplusContext3(requestCtx)
	bizUser := zplusUser.ZplusUser3(user)

	for i, item := range sampleItems {
		bizItem := zplusItem.ZplusItem3(item)

		contentFeature := bizItem.GetContent().GetFeatureInfo().GetContentInfo()
		contentFeature.Record.MultitaskScores = &content.MultiTaskScores{
			RankingScore: bizItem.Prediction.Ctr,
			ReadScore:    bizItem.Prediction.Cvr,
			ModelName:    bizItem.Prediction.ModelName,
			ModelVersion: bizItem.Prediction.ModelVersion,
			TaskScore: map[string]float64{
				"pCTR": bizItem.Prediction.Ctr,
				"pCVR": bizItem.Prediction.Cvr,
			},
		}
		contentFeature.Record.FinalInfo.FinalScore = bizItem.Prediction.Ctr
		contentFeature.Record.RankingIndex = int64(i)
		contentFeature.ZplusSearchContent.Ad.OcpcBid = bizItem.GetBill().OcpcBid

		featureSet := &feature.FeatureSet{
			User:             bizUser.Features.UserInfo,
			Context:          bizContext.Features.ReqFeature,
			RequestContent:   bizContext.Features.ReqContent,
			CandidateContent: []*feature.ContentInfo{contentFeature},
			Query:            &query.QueryInfo{QueryProfile: bizContext.Features.QueryInfo.QueryProfile},
		}

		key := featuresetdb.Key{
			RequestID: bizContext.RequestID,
			ContentID: bizItem.DocID,
		}
		//nolint:contextcheck // FIXME: 由于 zag 不支持为每个算子设置超时，所以这里暂时在算子内部自行 context.WithTimeout 来设置超时
		if err := l.FeatureSetKV.Set(ctx, key, featureSet); err != nil {
			log.Errorf(ctx, "write feature set: %v", err)
			continue
		}

	}

	return items, nil
}

func (l *FeatureLogger) sampleTopItems(items []*model.FrameItem) []*model.FrameItem {
	if len(items) <= l.MaxLogs {
		return items
	}

	sort.Stable(orderByByEcpmDesc(items))

	return items[:l.MaxLogs]
}

type orderByByEcpmDesc []*model.FrameItem

func (s orderByByEcpmDesc) Len() int {
	return len(s)
}

func (s orderByByEcpmDesc) Less(i, j int) bool {
	itemI := zplusItem.ZplusItem3(s[i])
	bidPriceI := itemI.GetBill().BidPrice

	itemJ := zplusItem.ZplusItem3(s[j])
	bidPriceJ := itemJ.GetBill().BidPrice

	bidI := math.Pow(bidPriceI, 1.5) //nolint:mnd // 不知道为什么要 bid_price ^ 1.5
	bidJ := math.Pow(bidPriceJ, 1.5) //nolint:mnd // 不知道为什么要 bid_price ^ 1.5

	return itemI.Prediction.Ctr*bidI > itemJ.Prediction.Ctr*bidJ
}

func (s orderByByEcpmDesc) Swap(i, j int) {
	s[i], s[j] = s[j], s[i]
}
