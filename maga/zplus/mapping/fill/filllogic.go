package fill

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"git.in.zhihu.com/go/base/telemetry/statsd"
	api "git.in.zhihu.com/one-rpc-go/grpc-promotion-deliver-grpc/promotion_deliver"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/util/json"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/adindustrytagdb"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/genericdb"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/mapping"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/mapping/fill/filler"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/mapping/fill/filler/extra"
	fillModel "git.in.zhihu.com/ad-engine/tower/maga/zplus/mapping/fill/filler/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/mapping/fill/filler/track"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"

	config2 "git.in.zhihu.com/go/cafe/config"
)

type Logic struct {
	*mapping.Paginator
	Filler FillerInterface

	IndustryTagKV db.KV[int64, int64] `option:"industryTagKV"`
}

func newTrackGenerator() (*track.Generator, error) {
	logURIKV, err := genericdb.NewApolloKV(config2.DefaultNamespace, genericdb.ParseAsString)
	if err != nil {
		return nil, err
	}
	logHaProxyURIKV, err := genericdb.NewApolloKV(config2.DefaultNamespace, genericdb.ParseAsString)
	if err != nil {
		return nil, err
	}

	bidURIKV, err := genericdb.NewApolloKV(config2.DefaultNamespace, genericdb.ParseAsString)
	if err != nil {
		return nil, err
	}

	plutusCallbackURLKV, err := genericdb.NewApolloKV(config2.DefaultNamespace, genericdb.ParseAsString)
	if err != nil {
		return nil, err
	}

	return track.NewGenerator(logURIKV, logHaProxyURIKV, bidURIKV, plutusCallbackURLKV), nil
}

func newExtraBuilder(tg *track.Generator) (extra.BuilderInterface, error) {
	logApolloKV, err := genericdb.NewApolloKV(config2.DefaultNamespace,
		func(bytes []byte) (map[string]map[string]string, error) {
			if string(bytes) == "" {
				return map[string]map[string]string{}, nil
			}
			cnf := make(map[string]map[string]string, 8)
			err := json.Unmarshal(bytes, &cnf)
			return cnf, err
		})
	if err != nil {
		return nil, err
	}

	adTrackCallbackURIKV, err := genericdb.NewApolloKV(config2.DefaultNamespace, genericdb.ParseAsString)
	if err != nil {
		return nil, err
	}

	videoViewAsClickTMKV, err := genericdb.NewApolloKV(config2.DefaultNamespace, func(bytes []byte) (map[string]int64, error) {
		if string(bytes) == "" {
			return map[string]int64{}, nil
		}
		cnf := make(map[string]int64, 8)
		err := json.Unmarshal(bytes, &cnf)
		return cnf, err
	})
	if err != nil {
		return nil, err
	}
	extraApolloKey := &extra.ExtraApollKey{
		CommonEdApollofKey:   "common_ed_fields_v2",
		CommonTrackApolloKey: "common_track_fields_v2",
		ZoneEdApolloKey:      "zone_ed_fields_v2",
		ZoneTrackApolloKey:   "zone_track_fields_v2",
	}

	return extra.NewFieldsBuilder(tg, adTrackCallbackURIKV, videoViewAsClickTMKV, logApolloKV, true, extraApolloKey), nil
}

func newBaseFiller(
	extraBuilder extra.BuilderInterface,
	industryTagKV db.KV[int64, int64],
) (*filler.BaseFiller, error) {
	bootAdvertiserKV, err := genericdb.NewApolloKV(config2.DefaultNamespace, func(bytes []byte) (*fillModel.BootAdvertisersConfig, error) {
		if string(bytes) == "" {
			return nil, errors.New("get boot advertisers config fail")
		}

		cnf := &fillModel.BootAdvertisersConfig{}
		err := json.Unmarshal(bytes, cnf)
		return cnf, err
	})
	if err != nil {
		return nil, err
	}
	return filler.NewBaseFiller(extraBuilder, industryTagKV, bootAdvertiserKV), nil
}

func newADIndustryTagKV() (db.KV[int64, string], error) {
	apollokv, err := genericdb.NewApolloKV(config2.DefaultNamespace, genericdb.ParseAsJSON[map[int64]string])
	if err != nil {
		return nil, err
	}
	return adindustrytagdb.NewAdIndustryTagKV(apollokv), nil
}

func NewLogic(name string, config map[string]string, filler FillerInterface) *Logic {
	logic := &Logic{
		Paginator: mapping.NewPaginator(name, config),
		Filler:    filler,
	}

	logic.Func = logic.Do

	logic.SetNeedSignal(true)
	return logic
}

func (l *Logic) InitLogic(name string, config map[string]string) (any, error) {
	l.Paginator = mapping.NewPaginator(name, config)
	l.Func = l.Do

	tg, err := newTrackGenerator()
	if err != nil {
		return nil, err
	}

	eb, err := newExtraBuilder(tg)
	if err != nil {
		return nil, err
	}

	baseFiller, err := newBaseFiller(eb, l.IndustryTagKV)
	if err != nil {
		return nil, err
	}

	searchBidBoostKV, err := genericdb.NewApolloKV(config2.DefaultNamespace, genericdb.ParseAsFloat64)
	if err != nil {
		return nil, err
	}

	adTagKV, err := newADIndustryTagKV()
	if err != nil {
		return nil, err
	}

	l.Filler = filler.NewSearchFiller(baseFiller, searchBidBoostKV, adTagKV)
	l.SetNeedSignal(true)
	return l, nil
}

func (l *Logic) Do(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	l.stat(items)
	l.deliverStat(requestCtx, user, items)

	results := l.Filler.FillPromotionContents(ctx, requestCtx, user, items)
	response := &api.GetPromotionContentResponse{
		Code:     1,
		Msg:      "success",
		Contents: results,
	}

	requestCtx.GetBizContext().Response = response
	return items, nil
}

func (l *Logic) deliverStat(requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) {

	platform := requestCtx.GetBizContext().PlatformType
	statsd.Count(fmt.Sprintf(deliverStat, platform), int64(len(items)))

	for _, item := range items {
		statsd.Count(fmt.Sprintf(creativeDeliverStat, requestCtx.GetBizContext().PlatformType, item.GetBizItem().CreativeID), 1)
	}
}

func (l *Logic) stat(items []*model.FrameItem) {
	const prefix = "zplus_engine.fill_resp.stat"
	const sep = "."
	var base float64 = 1000000
	for _, item := range items {
		bizItem := zplusItem.ZplusItem3(item)
		predict := bizItem.Prediction
		bill := bizItem.GetBill()
		selectedTitle := bizItem.Title
		if selectedTitle == nil {
			selectedTitle = &zplusItem.Title{Relation: &zplusItem.Relation{}}
		}
		reason := selectedTitle.Relation.Reason
		if bizItem.GetBill().OcpcSecondStage {
			statsd.TimeInMilliseconds(strings.Join([]string{prefix, "ocpc_ecpm"}, sep), bizItem.GetRanking().ECPM*base)
			statsd.TimeInMilliseconds(strings.Join([]string{prefix, "ocpc_rel_bid"}, sep), bizItem.GetBill().BidPrice*base)
			statsd.TimeInMilliseconds(strings.Join([]string{prefix, "ocpc_ctr"}, sep), bizItem.Prediction.Ctr*base)
		} else {
			statsd.TimeInMilliseconds(strings.Join([]string{prefix, "cpc_ecpm"}, sep), bizItem.GetRanking().ECPM*base)
			statsd.TimeInMilliseconds(strings.Join([]string{prefix, "cpc_rel_bid"}, sep), bizItem.GetBill().BidPrice*base)
			statsd.TimeInMilliseconds(strings.Join([]string{prefix, "cpc_ctr"}, sep), bizItem.Prediction.Ctr*base)
		}
		statsd.TimeInMilliseconds(strings.Join([]string{prefix, "ctr"}, sep), predict.Ctr*base)
		statsd.TimeInMilliseconds(strings.Join([]string{prefix, "cvr"}, sep), predict.Cvr*base)
		statsd.TimeInMilliseconds(strings.Join([]string{prefix, "deep_cvr"}, sep), predict.DeepCvr*base)
		statsd.TimeInMilliseconds(strings.Join([]string{prefix, "ecpm"}, sep), bizItem.GetRanking().ECPM*base)
		statsd.TimeInMilliseconds(strings.Join([]string{prefix, "ecpm_pre"}, sep), bizItem.GetRanking().PremiumECPM*base)
		statsd.TimeInMilliseconds(strings.Join([]string{prefix, "rank_score"}, sep), bizItem.GetRanking().RankScore*base)
		statsd.TimeInMilliseconds(strings.Join([]string{prefix, "bid_price"}, sep), bill.BidPrice*base)
		statsd.TimeInMilliseconds(strings.Join([]string{prefix, "ocpc_bid"}, sep), bill.OcpcBid*base)
		statsd.TimeInMilliseconds(strings.Join([]string{prefix, "ocpc_price"}, sep), bill.Cost*base)
		statsd.TimeInMilliseconds(strings.Join([]string{prefix, "relation_score"}, sep), selectedTitle.Relation.RelationScore*base)
		statsd.TimeInMilliseconds(strings.Join([]string{prefix, "original_relation_score"}, sep), bizItem.OriginalTitle.Relation.RelationScore*base)
		statsd.TimeInMilliseconds(strings.Join([]string{prefix, "ecpc_factor"}, sep), bizItem.GetRanking().AlgFactor.Ecpc*base)
		statsd.Increment(strings.Join([]string{prefix, "ocpc_stage", strconv.FormatBool(bill.OcpcSecondStage)}, sep))
		statsd.Increment(strings.Join([]string{prefix, "product_type", strconv.Itoa(bizItem.ProductType)}, sep))
		statsd.Increment(strings.Join([]string{prefix, "reason", replaceBrackets(reason)}, sep))
		statsd.Increment(strings.Join([]string{prefix, "rel_predicted", strconv.FormatBool(bizItem.OriginalTitle.Relation.RelPredicted)}, sep))
		statsd.Increment(strings.Join([]string{prefix, "select_title_type", strconv.Itoa(selectedTitle.SelectType)}, sep))
		statsd.Increment(strings.Join([]string{prefix, "image_type", strconv.FormatInt(bizItem.GetBusiness().ImageStyle, 10)}, sep))
		statsd.Increment(strings.Join([]string{prefix, "deliver_sum"}, sep))
	}
	statsd.TimeInMilliseconds(strings.Join([]string{prefix, "deliver_count"}, sep), float64(len(items)))
}

func replaceBrackets(s string) string {
	if len(s) == 0 {
		return "unknown"
	}
	s = strings.ReplaceAll(s, "(", "_")
	s = strings.ReplaceAll(s, ")", "_")
	s = strings.ReplaceAll(s, ",", "_")
	s = strings.ReplaceAll(s, ".", "_")
	s = strings.ReplaceAll(s, "|", "_")
	return s
}

const (
	deliverStat         = "content_deliver_assigner.deliver.zone.10001.platform.%v.count"
	creativeDeliverStat = "content_deliver_assigner.deliver.zone.10001.platform.%d.creative.%d.count"
)
