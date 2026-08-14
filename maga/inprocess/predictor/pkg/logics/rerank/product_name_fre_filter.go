package rerank

import (
	"context"
	"slices"
	"strconv"
	"strings"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/util"
	"git.in.zhihu.com/go/cafe/config"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
)

type ProductNameFreFilter struct {
	*model.FrameMappingLogic
}

func NewProductNameFreFilter(name string, config map[string]string) *ProductNameFreFilter {
	l := &ProductNameFreFilter{
		FrameMappingLogic: model.NewFrameMappingLogic(name, config),
	}
	l.MappingFunc = l.Mapping
	return l
}

func (m *ProductNameFreFilter) Mapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	userEffectSeqMap := util.GetUserEffectSeqMap(ctx, requestCtx)
	now := time.Now().Unix()

	if util.GetExpValue(requestCtx, "ad_member_h:en_fre_revert") == "1" {
		return nil
	}

	whiteProductName1 := config.GetString("whiteProductName1", "0")

	verifyAdids := config.GetStringArray("verifyOcpmAdids", ",", []string{})
	gf := util.GetGF(ctx, requestCtx)

	for _, item := range items {
		productName := util.GetProductNameString(ctx, item)
		productName = strings.ToLower(productName)
		if productName == whiteProductName1 {
			continue
		}

		costType := util.GetCostTypeInt(ctx, item)

		if costType != util.BidTypeOCPM {
			continue
		}

		adId := strconv.FormatInt(int64(util.GetAdID(ctx, item)), 10)
		if slices.Contains(verifyAdids, adId) {
			gf.Increament("plutus-predictor.verify.skip.product.%s.count", adId)
			continue
		}
		if v, ok := userEffectSeqMap[productName]; ok {
			c1, c2 := 0, 0
			for _, v2 := range v {

				if (now - v2) < 60*60 {
					c1 += 1
				}
			}
			if c1 >= 1 {
				item.SetString(ctx, util.FilterTagProductName, util.FilterTagProductName)
				continue
			}
			if c2 >= 3 {
				item.SetString(ctx, util.FilterTagProductName, util.FilterTagProductName2)
				continue
			}
		}
	}
	return nil
}
