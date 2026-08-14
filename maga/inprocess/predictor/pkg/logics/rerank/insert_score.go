package rerank

import (
	"context"
	"fmt"
	"os"
	"strconv"

	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/util"
	"golang.org/x/exp/rand"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/cafe/config"
)

type InsertScore struct {
	*model.FrameMappingLogic
	redisClient redis.Client
}

func NewInsertScore(name string, config map[string]string, redisClient redis.Client) *InsertScore {
	l := &InsertScore{
		FrameMappingLogic: model.NewFrameMappingLogic(name, config),
		redisClient:       redisClient,
	}
	l.MappingFunc = l.Mapping
	return l
}

func openInsert() bool {
	if os.Getenv("DIFF_MODE") == "1" {
		return false
	}
	openInsertScore := config.GetInt("openInsertScore", 0)
	if openInsertScore == 0 {
		return false
	}
	calcAvgScoreNumber5311Ratio := config.GetInt("ratioInsertScore", 10)

	randomNum := rand.Intn(100)
	return randomNum < calcAvgScoreNumber5311Ratio
}

func (m *InsertScore) Mapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	if !openInsert() {
		return nil
	}
	keepScoreNumber5311 := config.GetInt("keepScoreNumber5311", 10000)
	multipleScoreNumber5311 := config.GetInt("multipleScoreNumber5311", 100000000)
	_, err := m.redisClient.Pipelined(ctx, func(p redis.Pipeliner) error {
		scoreM := make(map[string]float64, 100)
		for _, item := range items {
			adID := util.GetAdID(ctx, item)
			if adID == 0 {
				continue
			}
			key := fmt.Sprintf("5311_score_list_%d", adID)
			five311Score := util.GetFive311Score(ctx, item)
			if five311Score == 0 {
				continue
			}
			five311Score *= float64(multipleScoreNumber5311)
			if v, ok := scoreM[key]; !ok {
				scoreM[key] = five311Score
			} else if five311Score > v {
				scoreM[key] = five311Score
			}
		}
		for k, v := range scoreM {
			if v == 0 {
				continue
			}
			vStr := strconv.FormatInt(int64(v), 10)
			p.LPush(ctx, k, vStr)
			p.LTrim(ctx, k, 0, int64(keepScoreNumber5311))
		}
		return nil
	})
	if err != nil {
		return nil
	}
	return nil
}
