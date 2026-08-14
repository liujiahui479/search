package coldstartzero

import (
	"context"
	"strconv"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/go/cafe/config"

	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/util"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
)

type ColdStartZeroRerank struct {
	*model.FrameMappingLogic
}

func NewColdStartZeroRerank(name string, config map[string]string) *ColdStartZeroRerank {
	l := &ColdStartZeroRerank{
		FrameMappingLogic: model.NewFrameMappingLogic(name, config),
	}
	l.MappingFunc = l.Mapping
	return l
}

func (m *ColdStartZeroRerank) Mapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	thresConfig := int64(config.GetInt("cold_start_zero_thres", 100000))
	cold_start_white_flag := config.GetBool("cold_start_white_flag", false)
	adIdList := config.GetStringArray("cold_start_white_list", ",", []string{})
	adIdSet := make(map[int32]struct{}, len(adIdList))
	for _, adId := range adIdList {
		adIdInt, err := strconv.Atoi(adId)
		if err != nil {
			continue
		}
		adIdSet[int32(adIdInt)] = struct{}{}
	}
	for _, item := range items {
		if cold_start_white_flag {
			adID, _ := item.GetInt32(ctx, plutusModel.AdID)
			if _, exists := adIdSet[adID]; exists {
				if action := util.GetAdActionsMonthTotal(ctx, item); action != nil && action.GetView() >= thresConfig {
					item.SetInt32(ctx, util.ColdStartZeroAd, 0)
				} else {
					item.SetInt32(ctx, util.ColdStartZeroAd, 1)
				}
			} else {
				item.SetInt32(ctx, util.ColdStartZeroAd, 0)
			}
		} else {
			item.SetInt32(ctx, util.ColdStartZeroAd, 0)
		}
	}
	return nil
}
