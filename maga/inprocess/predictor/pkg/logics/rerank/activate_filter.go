package rerank

import (
	"context"
	"slices"
	"strconv"
	"strings"

	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/util"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/cafe/config"
)

type ActivateFilter struct {
	*model.FrameMappingLogic
	redisClient redis.Client
}

func NewActivateFilter(name string, config map[string]string, redisClient redis.Client) *ActivateFilter {
	l := &ActivateFilter{
		FrameMappingLogic: model.NewFrameMappingLogic(name, config),
		redisClient:       redisClient,
	}
	l.MappingFunc = l.Mapping
	return l
}

func (m *ActivateFilter) Mapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	memberID, _ := user.DataMap().GetInt64(ctx, plutusModel.MemberID)
	if memberID == 0 {
		return nil
	}
	memberIDKey := strconv.FormatInt(memberID, 10)
	res, _ := m.redisClient.Get(ctx, memberIDKey).Result()

	productList := strings.Split(res, ",")

	verifyAdids := config.GetStringArray("verifyOcpmAdids", ",", []string{})
	gf := util.GetGF(ctx, requestCtx)

	productListMap := make(map[int64]struct{}, len(productList))
	for _, productStr := range productList {
		if productStr == "" {
			continue
		}
		productID, err := strconv.ParseInt(productStr, 10, 64)
		if err != nil {
			continue
		}
		if productID == 0 {
			continue
		}
		productListMap[productID] = struct{}{}
	}
	for _, item := range items {
		productUID, _ := item.GetInt64(ctx, util.ProductIDLong)
		costType, _ := item.GetInt32(ctx, util.CostType)

		if costType != util.BidTypeOCPM {
			continue
		}

		adId := strconv.FormatInt(int64(util.GetAdID(ctx, item)), 10)
		if slices.Contains(verifyAdids, adId) {
			gf.Increament("plutus-predictor.verify.skip.active.%s.count", adId)
			continue
		}
		if _, ok := productListMap[productUID]; ok {
			item.SetString(ctx, util.FilterTagActivate, util.FilterTagActivate)
			continue
		}
	}
	return nil
}
