package getbf

import (
	"context"
	"fmt"
	"hash/crc32"
	"strconv"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/util"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/box/statsd"
	"git.in.zhihu.com/go/cafe/config"
)

const (
	ItemKeyBF   = "bf"
	BfTypeUnify = "unify"
	bfExpNum    = 10
)

type GetBF struct {
	*model.FrameMappingLogic
	redisClient redis.Client
}

func NewGetBF(name string, config map[string]string, redisClient redis.Client) *GetBF {
	l := &GetBF{
		FrameMappingLogic: model.NewFrameMappingLogic(name, config),
		redisClient:       redisClient,
	}
	l.MappingFunc = l.Mapping
	return l
}

func (m *GetBF) Mapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	keyList := make([]string, 0, len(items))
	now := time.Now()
	date := now.Format("20060102")

	bfExpGroupIDThreshold := int8(config.GetInt("bf_exp_group_id_threshold", 0))

	bfExpExcludeCustIDList := config.GetStringArray("bf_exp_exclude_cust_ids", ",", []string{})
	bfExpExcludeCustIDSet := make(map[int64]struct{}, len(bfExpExcludeCustIDList))
	for _, s := range bfExpExcludeCustIDList {
		id, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			continue
		}
		bfExpExcludeCustIDSet[id] = struct{}{}
	}
	for _, item := range items {
		adID := util.GetAdID(ctx, item)
		key := fmt.Sprintf("ad-effect-pid-offline:-1:%d:test:%s:value", adID, date)
		keyList = append(keyList, key)
	}
	statsd.RecordTime("plutus-predictor.getbf.size", int64(len(keyList)))
	statsd.Increment("plutus-predictor.getbf.effect-pid")
	values, _ := m.redisClient.MGet(ctx, keyList...).Result()
	for index, v := range values {
		bf := 1.0
		switch data := v.(type) {
		case nil:
		case string:
			bf2, err := strconv.ParseFloat(data, 64)
			if err == nil {
				bf = bf2
			} else {
				log.Errorf(ctx, "plutus-predictor.getbf.parse_bf_float_error    %v    %v", data, err)
			}
		}

		adID := util.GetAdID(ctx, items[index])
		groupId := getGroupId(int64(adID))
		if groupId <= bfExpGroupIDThreshold {

			bf = 1.0
		}

		items[index].SetFloat64(ctx, util.Bf, bf)

		productUID, _ := items[index].GetInt64(ctx, util.ProductIDLong)
		if productUID != 0 {
			costType, _ := items[index].GetInt32(ctx, util.CostType)
			if costType == util.BidTypeOCPM {
				statsd.RecordTime(fmt.Sprintf("plutus-predictor.productUID.%d", productUID), int64(bf*1000))
				statsd.RecordTime(fmt.Sprintf("plutus-predictor.advid.%d", util.GetAdvertiserIDDefault(ctx, items[index])), int64(bf*1000))
				statsd.RecordTime(fmt.Sprintf("plutus-predictor.adID.%d", util.GetAdID(ctx, items[index])), int64(bf*1000))
			}
		}
	}
	return nil
}

func getGroupId(adId int64) int8 {
	hash := getGroupIDByCRC32(adId)
	groupID := int64(hash) % bfExpNum
	return int8(groupID + 1)
}

func getGroupIDByCRC32(adId int64) uint32 {
	str := strconv.FormatInt(adId, 10)
	hash := crc32.ChecksumIEEE([]byte(str))

	return hash
}
