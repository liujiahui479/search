package globalclickdb

import (
	"context"
	"errors"
	"fmt"
	"time"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"
	"github.com/spf13/cast"
)

var (
	secondValues = []string{"00", "01", "02", "03", "04", "05", "06", "07", "08", "09", "10", "11", "12", "13", "14", "15", "16", "17", "18", "19", "20", "21", "22", "23", "24", "25", "26", "27", "28", "29", "30", "31", "32", "33", "34", "35", "36", "37", "38", "39", "40", "41", "42", "43", "44", "45", "46", "47", "48", "49", "50", "51", "52", "53", "54", "55", "56", "57", "58", "59"}
	hourValues   = []string{"00", "01", "02", "03", "04", "05", "06", "07", "08", "09", "10", "11", "12", "13", "14", "15", "16", "17", "18", "19", "20", "21", "22", "23"}
)

type GlobalClickDB struct {
	RedisClient redis.Client `inject:"redis"`

	SecondN int `inject:"second_n"`
	HourN   int `inject:"hour_n"`

	global1DSecondClickRatio map[string]float64
	global7DSecondClickRatio map[string]float64
}

func (g *GlobalClickDB) InitKV(config map[string]string) (any, error) {
	var err error
	g.global7DSecondClickRatio, g.global1DSecondClickRatio, err = g.load(context.Background())
	if err != nil {
		return nil, err
	}
	go g.asyncLoad()
	return g, nil
}

func (g *GlobalClickDB) Get() (global1DSecondClickRatio, global7DSecondClickRatio map[string]float64) {
	return g.global1DSecondClickRatio, g.global7DSecondClickRatio
}

func (g *GlobalClickDB) asyncLoad() {
	for {
		time.Sleep(time.Minute * 5)
		ctx := context.Background()
		global7DSecondClickRatio, global1DSecondClickRatio, err := g.load(ctx)
		if err != nil {
			log.Errorf(ctx, "async load GlobalClickDB error: %v", err)
			continue
		}
		g.global7DSecondClickRatio = global7DSecondClickRatio
		g.global1DSecondClickRatio = global1DSecondClickRatio
	}
}

func (g *GlobalClickDB) load(ctx context.Context) (global7DSecondClickRatio, global1DSecondClickRatio map[string]float64, err error) {
	t := time.Now()

	global7DSecondClick, err := g.loadSecondClick(ctx, "7d", t, g.SecondN)
	if err != nil {
		return nil, nil, err
	}

	global7DhourClick, err := g.loadHourClick(ctx, "7d", t, g.HourN)
	if err != nil {
		return nil, nil, err
	}

	global7DSecondClickRatio = secondClickRatios(global7DSecondClick, global7DhourClick)

	global1DSecondClick, err := g.loadSecondClick(ctx, "1d", t, g.SecondN)
	if err != nil {
		return nil, nil, err
	}

	global1DhourClick, err := g.loadHourClick(ctx, "1d", t, g.HourN)
	if err != nil {
		return nil, nil, err
	}

	global1DSecondClickRatio = secondClickRatios(global1DSecondClick, global1DhourClick)

	return global7DSecondClickRatio, global1DSecondClickRatio, nil
}

func secondClickRatios(secondClick, hourClick map[string]int64) map[string]float64 {
	if len(secondClick) == 0 {
		return nil
	}
	out := make(map[string]float64, len(secondClick))
	for k, v := range secondClick {
		if len(k) != 14 {
			continue
		}
		d := k[:10]
		if denom := hourClick[d]; denom != 0 {
			out[k] = float64(v) / float64(denom)
		}
	}
	return out
}

func (g *GlobalClickDB) loadSecondClick(ctx context.Context, period string, t time.Time, n int) (map[string]int64, error) {
	result := make(map[string]int64, n*len(secondValues))
	for i := 0; i < n; i++ {
		minuteT := t.Add(time.Duration(i) * time.Minute)
		click, err := g.getMarketSecondClick(ctx, period, minuteT)
		if err != nil {
			return nil, err
		}
		for k, v := range click {
			result[k] = v
		}
	}
	return result, nil
}

func (g *GlobalClickDB) loadHourClick(ctx context.Context, period string, t time.Time, n int) (map[string]int64, error) {
	result := make(map[string]int64, n*len(hourValues))
	for i := 0; i < n; i++ {
		hourT := t.Add(time.Duration(i) * time.Hour)
		click, err := g.getMarketHourClick(ctx, period, hourT)
		if err != nil {
			return nil, err
		}
		for k, v := range click {
			result[k] = v
		}
	}
	return result, nil
}

func (g *GlobalClickDB) getMarketSecondClick(ctx context.Context, period string, t time.Time) (map[string]int64, error) {
	if period != "7d" && period != "1d" {
		return nil, errors.New("period must be 7d or 1d")
	}
	var targetTime time.Time
	if period == "7d" {
		targetTime = t.Add(-7 * 24 * time.Hour)
	} else {
		targetTime = t.Add(-1 * 24 * time.Hour)
	}
	minute := targetTime.Format("200601021504")
	key := fmt.Sprintf("ad-effect:click:global:%s:sec_minute:%s", period, minute)

	values, err := g.RedisClient.HMGet(ctx, key, secondValues...).Result()
	if err != nil {
		return nil, err
	}

	result := make(map[string]int64, len(secondValues))
	for i, value := range values {
		result[fmt.Sprintf("%s%s", t.Format("200601021504"), secondValues[i])] = cast.ToInt64(value)
	}
	return result, nil
}

func (g *GlobalClickDB) getMarketHourClick(ctx context.Context, period string, t time.Time) (map[string]int64, error) {
	if period != "7d" && period != "1d" {
		return nil, errors.New("period must be 7d or 1d")
	}
	var targetTime time.Time
	if period == "7d" {
		targetTime = t.Add(-7 * 24 * time.Hour)
	} else {
		targetTime = t.Add(-1 * 24 * time.Hour)
	}
	dayStr := targetTime.Format("20060102")
	key := fmt.Sprintf("ad-effect:click:global:%s:hour_day:%s", period, dayStr)

	values, err := g.RedisClient.HMGet(ctx, key, hourValues...).Result()
	if err != nil {
		return nil, err
	}
	result := make(map[string]int64, len(hourValues))
	for i, value := range values {
		result[fmt.Sprintf("%s%s", t.Format("20060102"), hourValues[i])] = cast.ToInt64(value)
	}
	return result, nil
}
