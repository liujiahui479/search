package itemredisfeature

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/basic/rpc"
	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/db/featuredb"
	ai "git.in.zhihu.com/pb-go/zai-proto/ai/content_grpc"

	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/option"
	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/db/adactiondb"
	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/db/cache"
	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/db/costratedb"
	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/db/creativemergedb"
	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/db/peaction"
	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/util"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/pb-go/ad-proto/ad"
	"github.com/chenyanchen/db"
)

type ItemRedisFeature struct {
	*model.FrameMappingLogic
	redisClient     redis.Client
	kvConfig        option.Cache
	adActionKV      db.BatchKV[adactiondb.Key, *ad.AdActionStatisticMetric]
	peActionKV      db.BatchKV[string, *ad.AdStatisticMetricEntry]
	creativeMergeKV db.BatchKV[string, *ad.CreativeInfo]
	costRateKV      db.BatchKV[string, float64]
	featureKV       db.BatchKV[featuredb.KeyEmb, []float32]
	featureKV2      db.BatchKV[featuredb.Key2Emb, []float32]
	actionType      string
	embService      ai.UnifiedEmbeddingServiceClient
}

func NewItemRedisFeature(name string, config map[string]string, redisClient redis.Client, actionType string) *ItemRedisFeature {
	opt := option.Cache{
		TTL:             30 * time.Minute,
		Capacity:        65535,
		Policy:          "lru",
		Smooth:          true,
		TaskCapacity:    10000,
		TaskTimeOut:     100 * time.Millisecond,
		ProcessPageSize: 200,
		SrcLimitBySec:   1,
	}
	adActionKVOpt := option.Cache{
		TTL:             30 * time.Minute,
		Capacity:        327675,
		Policy:          "lru",
		Smooth:          true,
		TaskCapacity:    10000,
		TaskTimeOut:     100 * time.Millisecond,
		SrcLimitBySec:   1,
		ProcessPageSize: 200,
	}
	l := &ItemRedisFeature{
		FrameMappingLogic: model.NewFrameMappingLogic(name, config),
		redisClient:       redisClient,
		actionType:        actionType,
		kvConfig:          opt,
	}
	embService, embServiceErr := rpc.NewRpcService().NewAIEmbService()
	if embServiceErr != nil {
		log.Fatalf(context.Background(), "init embService err:%v", embServiceErr)
	}
	l.embService = embService
	l.creativeMergeKV = cache.NewAsyncBatch[string, *ad.CreativeInfo]("creativeMergeKV", opt, creativemergedb.NewCreativeMergeKV(l.redisClient))
	l.adActionKV = cache.NewAsyncBatch[adactiondb.Key, *ad.AdActionStatisticMetric]("adActionKV", adActionKVOpt, adactiondb.NewAdActionKV(l.redisClient))
	l.peActionKV = cache.NewAsyncBatch[string, *ad.AdStatisticMetricEntry]("peActionKV", opt, peaction.NewPeActionKV(l.redisClient))
	l.costRateKV = cache.NewAsyncBatch[string, float64]("adTcbrKV", opt, costratedb.NewConstRateKV(l.redisClient))
	l.featureKV = cache.NewAsyncBatch[featuredb.KeyEmb, []float32]("creative-text", opt, featuredb.NewItemFeatureKV(l.redisClient, l.embService))
	l.featureKV2 = cache.NewAsyncBatch[featuredb.Key2Emb, []float32]("creative-text2", opt, featuredb.NewItemFeature2KV(l.redisClient, l.embService))

	l.MappingFunc = l.getItemFeature
	return l
}

func (r *ItemRedisFeature) doCMerge(ctx context.Context, items []*model.FrameItem) {
	keyList := make([]string, 0, len(items))

	for _, item := range items {
		key := fmt.Sprintf("cmerge:%s", *util.GetCreativeIDString(ctx, item))
		keyList = append(keyList, key)
	}

	get, err := r.creativeMergeKV.Get(ctx, keyList)
	if err != nil {
		log.Errorf(ctx, "doCMerge get creative merge failed, err: %v", err)
		return
	}

	for index, key := range keyList {
		if obj, ok := get[key]; ok {
			items[index].SetMap(ctx, util.CreativeMerge, obj)
		}
	}
}

func (r *ItemRedisFeature) doAdTcbr(ctx context.Context, requestCtx *model.FrameRequestContext, items []*model.FrameItem) {
	keyList := make([]string, 0, len(items))

	for _, item := range items {
		key := fmt.Sprintf("ad-tcbr:%s:%d", util.GetZonIDString(ctx, requestCtx), util.GetAdID(ctx, item))
		keyList = append(keyList, key)
	}

	get, err := r.costRateKV.Get(ctx, keyList)
	if err != nil {
		log.Errorf(ctx, "doAdTcbr get ad tcbr failed, err: %v", err)
		return
	}

	for index, key := range keyList {
		if v, ok := get[key]; ok {
			items[index].SetFloat64(ctx, util.CostRate, v)
		}
	}
}

func (r *ItemRedisFeature) doPeAction(ctx context.Context, items []*model.FrameItem) {
	keys := make([]string, 0, len(items))
	for _, item := range items {
		key := fmt.Sprintf("ad-effect:user-ac:%d:%d", util.GetAdID(ctx, item), util.GetCreativeID(ctx, item))
		keys = append(keys, key)
	}

	get, err := r.peActionKV.Get(ctx, keys)
	if err != nil {
		log.Errorf(ctx, "doPeAction get pe action failed, err: %v", err)
		return
	}

	for index, key := range keys {
		if v, ok := get[key]; ok {
			items[index].SetMap(ctx, util.PeAction, v)
		}
	}
}

//nolint:unused
func convertInt64(a interface{}) *int64 {
	t1, ok := a.(string)
	if ok {
		t2, err := strconv.ParseInt(t1, 10, 64)
		if err == nil {
			return &t2
		}
	}
	t2 := int64(0)
	return &t2
}

//nolint:unused
func convertFloat64(a interface{}) *float64 {
	t1, ok := a.(string)
	if ok {
		t2, err := strconv.ParseFloat(t1, 64)
		if err == nil {
			return &t2
		}
	}
	t2 := float64(0)
	return &t2
}

func (r *ItemRedisFeature) doCreativeView(ctx context.Context, items []*model.FrameItem) {
	keyList := make([]string, 0, len(items))
	for _, item := range items {
		keyList = append(keyList, *util.GetCreativeIDString(ctx, item))
	}
	valueList, err := r.redisClient.MGet(ctx, keyList...).Result()
	if err != nil {
		return
	}
	if len(valueList) != len(keyList) {
		return
	}
	for index, v := range valueList {
		switch data := v.(type) {
		case string:
			viewNumber, err := strconv.ParseInt(data, 10, 64)
			if err != nil {
				viewNumber = 0
			}
			util.SetCreativeViewNumber(ctx, items[index], viewNumber)
		}
	}
}

func (r *ItemRedisFeature) doAdAction(ctx context.Context, items []*model.FrameItem, typee string, day string, key2 string, requestCtx *model.FrameRequestContext) {
	zoneID := util.GetZonIDInt32(ctx, requestCtx)
	keys := make([]adactiondb.Key, 0, len(items))
	for _, item := range items {
		var key string
		id := int64(0)
		if typee == "ad" {
			id = int64(util.GetAdID(ctx, item))
		} else if typee == "campaign" {
			id = util.GetCampaignIDInt64(ctx, item)
		}
		if day != "" {
			key = fmt.Sprintf("ad-effect:%s:%s:%d", typee, day, id)
		} else {
			key = fmt.Sprintf("ad-effect:%s:%d", typee, id)
		}
		if typee == "ad" {
			key += fmt.Sprintf(":%d", zoneID)
		}
		switch key2 {
		case "AdActionsLastNHour":
			t1 := time.Now().Add(time.Hour * -1)
			t2 := t1.Hour()
			key = fmt.Sprintf("ad-effect:ad:hourly:%s%d:%d:%d", day[4:], t2, id, zoneID)
		case "AdActionsMonthTotal":
			key = fmt.Sprintf("ad-effect:ad:%d", int64(util.GetAdID(ctx, item)))
		default:
		}
		keys = append(keys, adactiondb.Key{RedisKey: key, AdID: id})
	}

	res, err := r.adActionKV.Get(ctx, keys)
	if err != nil {
		log.Errorf(ctx, "doAdAction get ad action failed, err: %v", err)
		return
	}

	for idx, key := range keys {
		item := items[idx]
		if v, ok := res[key]; ok {
			item.SetMap(ctx, key2, v)
		}
	}
}

func (r *ItemRedisFeature) doTextEmb(ctx context.Context, items []*model.FrameItem) {
	keyList := make([]featuredb.KeyEmb, 0, len(items))

	for _, item := range items {
		ele := &featuredb.KeyEmb{}
		key := fmt.Sprintf("creative_text_emb_%d8888", util.GetCreativeID(ctx, item))
		ele.F1 = key
		title, _ := item.GetString(ctx, util.CreativeTitle)
		desc, _ := item.GetString(ctx, util.CreativeDescription)
		ele.F2 = title + " " + desc
		keyList = append(keyList, *ele)
	}
	res, err := r.featureKV.Get(ctx, keyList)
	if err != nil {
		log.Errorf(ctx, "doTextEmb get creative text emb feature failed, err: %v", err)
		return
	}
	for index, key := range keyList {
		if emb_arr, ok := res[key]; ok {
			util.SetCreativeTextEmb(ctx, items[index], emb_arr)
		}
	}
}

func (r *ItemRedisFeature) doImageEmb(ctx context.Context, items []*model.FrameItem) {
	keyList := make([]featuredb.Key2Emb, 0, len(items))

	for _, item := range items {
		token, _ := item.GetString(ctx, util.CreativeImageToken)
		if token == "" {

			continue
		}
		ele := &featuredb.Key2Emb{}
		key := fmt.Sprintf("creative_text_emb_%d9999", util.GetCreativeID(ctx, item))
		ele.F1 = key
		ele.F2 = token
		keyList = append(keyList, *ele)
	}
	res, err := r.featureKV2.Get(ctx, keyList)
	if err != nil {
		log.Errorf(ctx, "do ImageEmb get creative image emb feature failed, err: %v", err)
		return
	}
	for index, key := range keyList {
		if emb_arr, ok := res[key]; ok {
			util.SetCreativeImageEmb(ctx, items[index], emb_arr)
		}
	}
}

func (r *ItemRedisFeature) getItemFeature(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	switch r.actionType {
	case "cmerge":
		r.doCMerge(ctx, items)
	case "ad-tcbr":
		r.doAdTcbr(ctx, requestCtx, items)
	case "PeAction":
		r.doPeAction(ctx, items)
	case "AdActionsToday":
		r.doAdAction(ctx, items, "ad", time.Now().Format("20060102"), util.AdActionsToday, requestCtx)
	case "AdActionsLastNHour":
		r.doAdAction(ctx, items, "ad", time.Now().Format("20060102"), util.AdActionsLastNHour, requestCtx)
	case "AdActionsYesterday":
		r.doAdAction(ctx, items, "ad", (time.Now().AddDate(0, 0, -1)).Format("20060102"), util.AdActionsYesterday, requestCtx)
	case "AdActionsDBYesterday":
		r.doAdAction(ctx, items, "ad", (time.Now().AddDate(0, 0, -2)).Format("20060102"), util.AdActionsDBYesterday, requestCtx)
	case "AdActionsMonth":
		r.doAdAction(ctx, items, "ad", "", util.AdActionsMonth, requestCtx)
	case "AdActionsMonthTotal":
		r.doAdAction(ctx, items, "ad", "", util.AdActionsMonthTotal, requestCtx)
	case "CampaignActionsYesterday":
		r.doAdAction(ctx, items, "campaign", (time.Now().AddDate(0, 0, -1)).Format("20060102"), util.CampaignActionsYesterday, requestCtx)
	case "CampaignActionsDBYesterday":
		r.doAdAction(ctx, items, "campaign", (time.Now().AddDate(0, 0, -2)).Format("20060102"), util.CampaignActionsDBYesterday, requestCtx)
	case "creative_view":
		r.doCreativeView(ctx, items)
	case "text_emb":
		r.doTextEmb(ctx, items)
	case "image_emb":
		r.doImageEmb(ctx, items)
	default:
	}
	return nil
}
