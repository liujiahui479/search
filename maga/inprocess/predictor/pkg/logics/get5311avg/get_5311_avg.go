package get5311avg

import (
	"context"
	"fmt"
	"os"
	"strconv"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/cafe/config"
	"golang.org/x/exp/rand"

	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/util"
)

const (
	ItemKeyBF = "bf"
)

type Get5311Avg struct {
	*model.FrameMappingLogic
	redisClient redis.Client
}

func NewGet5311Avg(name string, config map[string]string, redisClient redis.Client) *Get5311Avg {
	l := &Get5311Avg{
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
	openInsertScore := config.GetInt("oepnGet5311Avg", 0)
	if openInsertScore == 0 {
		return false
	}
	ratioGet5311Avg := config.GetInt("ratioGet5311Avg", 10)

	randomNum := rand.Intn(100)
	return randomNum < ratioGet5311Avg
}

func (m *Get5311Avg) Mapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	if len(items) == 0 {
		return nil
	}

	if !openInsert() {
		return nil
	}
	dupM := make(map[string]struct{}, len(items))
	for _, item := range items {
		adID := util.GetAdID(ctx, item)
		key := fmt.Sprintf("5311_score_list_%d", adID)
		if _, ok := dupM[key]; ok {
			continue
		}
		dupM[key] = struct{}{}
	}

	keyList := make([]string, 0, len(dupM))
	calcAvgScoreNumber5311Ratio := config.GetInt("calcAvgScoreNumber5311Ratio", 10)
	keepScoreNumber5311 := config.GetInt("keepScoreNumber5311", 10000)

	for k := range dupM {
		randomNumber := rand.Intn(101)
		if randomNumber > calcAvgScoreNumber5311Ratio {
			continue
		}
		keyList = append(keyList, k)
	}

	cmds, err := m.redisClient.Pipelined(ctx, func(p redis.Pipeliner) error {
		for _, key := range keyList {
			p.LRange(ctx, key, 0, int64(keepScoreNumber5311))
		}
		return nil
	})
	if err != nil {
		return nil
	}

	valueList := make([][]string, 0, len(cmds))
	for _, cmd := range cmds {
		values, err := cmd.(*redis.StringSliceCmd).Result()
		if err != nil {
			return err
		}
		valueList = append(valueList, values)
	}

	res := make(map[string]string, len(keyList))

	for index, row := range valueList {
		key := fmt.Sprintf("avg_%s", keyList[index])
		s := int64(0)
		c := int64(0)
		for _, str := range row {
			f, err := strconv.ParseInt(str, 10, 64)
			if err != nil {
				continue
			}
			s += f
			c += 1
		}
		if c < int64(keepScoreNumber5311)-100 || c <= 0 {
			continue
		}
		avg := int64(s / c)
		res[key] = strconv.FormatInt(avg, 10)
	}

	if len(res) == 0 {
		return nil
	}

	m.redisClient.MSet(ctx, res)
	return nil
}
