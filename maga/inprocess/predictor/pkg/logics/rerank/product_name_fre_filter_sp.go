package rerank

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/util"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	"git.in.zhihu.com/go/base/redis"
)

type ProductNameFreFilterSp struct {
	*model.FrameMappingLogic
	redisClient redis.Client
	hour1thresh string
	hour3thresh string
	hour6thresh string
}

func NewProductNameFreFilterSp(name string, config map[string]string, redisClient redis.Client, hour1thresh, hour3thresh, hour6thresh string) *ProductNameFreFilterSp {
	l := &ProductNameFreFilterSp{
		FrameMappingLogic: model.NewFrameMappingLogic(name, config),
		redisClient:       redisClient,
		hour1thresh:       hour1thresh,
		hour3thresh:       hour3thresh,
		hour6thresh:       hour6thresh,
	}
	l.MappingFunc = l.Mapping
	return l
}

func (m *ProductNameFreFilterSp) Mapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	now := time.Now().Unix()

	memberID := util.GetMemberIDInt64(ctx, user)
	key := fmt.Sprintf("ad-eff-seq:%d", memberID)
	viewList, _ := m.redisClient.ZRange(ctx, key, 0, -1).Result()
	if len(viewList) == 0 {
		return nil
	}

	cidTimeMap := make(map[string]int64, 0)
	for _, value := range viewList {
		viewListSplit := strings.Split(value, "|")
		if len(viewListSplit) < 4 {
			continue
		}
		cid := viewListSplit[3]
		eventTime, _ := strconv.ParseInt(viewListSplit[1], 10, 64)
		cidTimeMap[cid] = eventTime / 1000
	}
	hour1threshParam, _ := strconv.ParseInt(m.hour1thresh, 10, 64)
	hour3threshParam, _ := strconv.ParseInt(m.hour3thresh, 10, 64)
	hour6threshParam, _ := strconv.ParseInt(m.hour6thresh, 10, 64)
	for _, item := range items {
		costType := util.GetCostTypeInt(ctx, item)

		if costType != util.BidTypeOCPM {
			continue
		}
		creativeID, _ := item.GetInt32(ctx, plutusModel.CreativeID)
		creativeIDString := strconv.FormatInt(int64(creativeID), 10)

		for cid, vtime := range cidTimeMap {
			c1, c2, c3 := 0, 0, 0
			if cid == creativeIDString {

				if (now - vtime) < 60*60*3 {
					c1 += 1
				}

				if (now - vtime) < 60*60*6 {
					c2 += 1
				}

				if (now - vtime) < 60*60*12 {
					c3 += 1
				}
			}

			if int64(c1) >= hour1threshParam {
				item.SetString(ctx, util.FilterTagCreative, util.FilterTagCreative)
				continue
			}

			if int64(c2) >= hour3threshParam {
				item.SetString(ctx, util.FilterTagCreative, util.FilterTagCreative)
				continue
			}

			if int64(c3) >= hour6threshParam {
				item.SetString(ctx, util.FilterTagCreative, util.FilterTagCreative)
				continue
			}
		}
	}
	return nil
}
