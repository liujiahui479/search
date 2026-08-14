package usereffectseq

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/util"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/box/statsd"
)

type ParseUserEffectSeq struct {
	*model.FrameUserLogic
	redisClient redis.Client
}

func NewParseUserEffectSeq(name string, config map[string]string, redisClient redis.Client) *ParseUserEffectSeq {
	l := &ParseUserEffectSeq{
		FrameUserLogic: model.NewFrameUserLogic(name, config),
		redisClient:    redisClient,
	}
	l.UserFunc = l.getFeature
	return l
}

//nolint:nilerr
func (r *ParseUserEffectSeq) getFeature(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {
	userEffectSeq := util.GetUserEffectSeq(ctx, requestCtx)
	keyList := make([]string, 0)
	for _, a := range userEffectSeq {
		b := strings.Split(a, "|")
		if len(b) < 8 {
			continue
		}
		productUID, err := strconv.ParseInt(b[7], 10, 64)
		if err != nil {
			continue
		}
		keyList = append(keyList, fmt.Sprintf("pppproduct_id_%d", productUID))
	}
	if len(keyList) == 0 {
		return nil
	}
	res, err := r.redisClient.MGet(ctx, keyList...).Result()
	if err != nil {
		return nil
	}
	productIDMap := make(map[string]string, 0)
	for index, v := range res {
		switch data := v.(type) {
		case string:
			key := keyList[index]
			productIDMap[key] = data
		default:
		}
	}
	requestCtx.DataMap().SetMap(ctx, util.ProductIDMap, productIDMap)

	f1, f2 := 0, 0
	m := make(map[string][]int64, 100)
	for _, a := range userEffectSeq {
		b := strings.Split(a, "|")
		if len(b) < 8 {
			continue
		}
		productUID, err := strconv.ParseInt(b[7], 10, 64)
		if err != nil {
			continue
		}
		zoneID, err := strconv.ParseInt(b[2], 10, 64)
		if err != nil {
			continue
		}
		if zoneID == 5311 {
			continue
		}
		ts, err := strconv.ParseInt(b[1], 10, 64)
		if err != nil {
			continue
		}
		ts /= 1000

		f1 += 1
		if v, ok := productIDMap[fmt.Sprintf("pppproduct_id_%d", productUID)]; ok {
			v = strings.ToLower(v)

			f2 += 1
			if _, ok := m[v]; !ok {
				m[v] = []int64{ts}
			} else {
				m[v] = append(m[v], ts)
			}
		}
	}
	if f1 > 0 {
		statsd.RecordTime("plutus-predictor.product_name_get_ratio", int64(f2*100/f1))
	}
	requestCtx.DataMap().SetMap(ctx, util.UserEffectSeqMap, m)
	return nil
}
