package ecpc

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"sync"
	"time"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

const (
	ecpcGoalOrder = 1
	ecpcGoalClue  = 2

	ecpcMinBoundary = 0.1
	ecpcMaxBoundary = 2.5

	ecpcTagHoldback      = 0
	ecpcTagBaseRTIterate = 2

	refreshBaseSeconds = 180
	refreshRandSeconds = 180
)

type realItem struct {
	view          int64
	pClicks       float64
	pPluginClicks float64
	pDConvs       float64
}

type FeedECPCLogic struct {
	Rdb        redis.Client `inject:"redis"`
	IsHoldback bool         `inject:"isHoldback"`

	mu                   sync.RWMutex
	smoothLastTwoInfoMap map[string]realItem
}

func (l *FeedECPCLogic) Load(ctx context.Context, _ string, _ map[string]string) error {
	if l.smoothLastTwoInfoMap == nil {
		l.smoothLastTwoInfoMap = make(map[string]realItem)
	}
	if err := l.refreshData(ctx); err != nil {
		return fmt.Errorf("load ecpc realtime data: %w", err)
	}

	go l.refreshLoop()
	return nil
}

func (l *FeedECPCLogic) ProcessMapping(_ context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser, items []*model.FrameItem) error {
	zoneID := requestCtx.GetBizContext().ZoneID
	for _, frameItem := range items {
		item := zplusItem.ZplusItem3(frameItem)
		if item == nil || item.Promotion == nil || item.Ranking == nil || item.Bill == nil {
			continue
		}
		if item.GetRanking().AlgFactor == nil {
			item.GetRanking().AlgFactor = &zplusItem.AlgFactor{}
		}

		ecpcStatus := int64(item.Promotion.EcpcStatus)
		if ecpcStatus < ecpcGoalOrder {
			continue
		}

		ecpcTag := int64(ecpcTagHoldback)
		if !l.IsHoldback {
			ecpcTag = ecpcTagBaseRTIterate
			historyDvr := l.getFlowAnchor(item, ecpcStatus, ecpcTag)

			pDeepCvr := -1.0
			if item.GetBill().OcpcSecondStage {
				if item.Prediction.Cvr > 0 {
					pDeepCvr = item.Prediction.DeepCvr / item.Prediction.Cvr
				}
			} else {
				pDeepCvr = item.Prediction.DeepCvr
			}

			ecpcFactor := 1.0
			if pDeepCvr > 0 && pDeepCvr < 1 && historyDvr > 0 && historyDvr < 1 {
				ecpcFactor = pDeepCvr / historyDvr
			}
			safeEcpcFactor := math.Min(ecpcMaxBoundary, math.Max(ecpcMinBoundary, ecpcFactor))

			bidPrice := item.GetBill().BidPrice
			if item.GetBill().OcpcBid > 0 {
				bidPrice = item.GetBill().OcpcBid
			}
			if bidPrice <= 0 {
				bidPrice = item.Promotion.GetCpcBidPriceByZoneID(zoneID)
			}
			bidPrice *= safeEcpcFactor
			if item.GetBill().OcpcBid > 0 {
				item.GetBill().OcpcBid = bidPrice
			}
			item.GetBill().BidPrice = bidPrice
			if item.GetBill().OcpcResult != nil {
				item.GetBill().OcpcResult.BidPrice = bidPrice
			}

			item.Prediction.BidWeight = safeEcpcFactor
			item.Prediction.HistoryPDvr = historyDvr
			item.GetRanking().AlgFactor.Ecpc = safeEcpcFactor
			if item.GetRanking().BfFactor != nil {
				item.GetRanking().BfFactor.EcpcBf = float32(safeEcpcFactor)
				item.GetRanking().BfFactor.FinalBf *= item.GetRanking().BfFactor.EcpcBf
			}
		}
	}
	return nil
}

func (l *FeedECPCLogic) getFlowAnchor(item *zplusItem.Item, ecpcStatus int64, ecpcTag int64) float64 {
	creativeID := item.GetCreative().CreativeID
	l.mu.RLock()
	rtItem := l.smoothLastTwoInfoMap[strconv.FormatInt(creativeID, 10)+":"+strconv.FormatInt(ecpcStatus, 10)+":"+strconv.FormatInt(ecpcTag, 10)]
	l.mu.RUnlock()

	numerator := rtItem.pDConvs
	denominator := rtItem.pClicks
	if item.GetBill().OcpcSecondStage {
		denominator = rtItem.pPluginClicks
	}
	if rtItem.view > 100 && denominator > 0 && numerator < denominator {
		return numerator / denominator
	}
	return -1
}

func (l *FeedECPCLogic) refreshLoop() {
	for {
		time.Sleep(time.Second * time.Duration(refreshBaseSeconds+time.Now().UnixNano()%refreshRandSeconds))
		if err := l.refreshData(context.Background()); err != nil {
			log.Errorf(context.Background(), "refresh ecpc realtime data: %v", err)
		}
	}
}

func (l *FeedECPCLogic) refreshData(ctx context.Context) error {
	today := time.Now().Format("20060102")
	yesterday := time.Now().AddDate(0, 0, -1).Format("20060102")
	next := make(map[string]realItem)

	for _, ecpcStatus := range []int64{ecpcGoalOrder, ecpcGoalClue} {
		creativeIDs, err := l.getCreativeIDs(ctx, today, ecpcStatus)
		if err != nil {
			return err
		}
		for _, creativeID := range creativeIDs {
			for _, ecpcTag := range []int64{ecpcTagHoldback, 1, ecpcTagBaseRTIterate} {
				todayItem := l.fetchRealItem(ctx, today, creativeID, ecpcStatus, ecpcTag)
				yesterdayItem := l.fetchRealItem(ctx, yesterday, creativeID, ecpcStatus, ecpcTag)
				alpha := 0.0
				if todayItem.view >= 1000 {
					alpha = 1
				} else if todayItem.view > 0 {
					alpha = float64(todayItem.view) / 1000
				}
				next[strconv.FormatInt(creativeID, 10)+":"+strconv.FormatInt(ecpcStatus, 10)+":"+strconv.FormatInt(ecpcTag, 10)] = realItem{
					view:          int64(alpha*float64(todayItem.view) + (1-alpha)*float64(yesterdayItem.view)),
					pClicks:       alpha*todayItem.pClicks + (1-alpha)*yesterdayItem.pClicks,
					pPluginClicks: alpha*todayItem.pPluginClicks + (1-alpha)*yesterdayItem.pPluginClicks,
					pDConvs:       alpha*todayItem.pDConvs + (1-alpha)*yesterdayItem.pDConvs,
				}
			}
		}
	}

	l.mu.Lock()
	l.smoothLastTwoInfoMap = next
	l.mu.Unlock()
	return nil
}

func (l *FeedECPCLogic) getCreativeIDs(ctx context.Context, date string, ecpcStatus int64) ([]int64, error) {
	redisKey := "ad-zplus:ad-creative-ecpc-set:" + date + ":" + strconv.FormatInt(ecpcStatus, 10)
	values, err := l.Rdb.SMembers(ctx, redisKey).Result()
	if err != nil {
		return nil, fmt.Errorf("get ecpc creative ids by key %s: %w", redisKey, err)
	}
	creativeIDs := make([]int64, 0, len(values))
	for _, value := range values {
		creativeID, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			log.Errorf(ctx, "parse ecpc creative id by key %s value %s: %v", redisKey, value, err)
			continue
		}
		creativeIDs = append(creativeIDs, creativeID)
	}
	return creativeIDs, nil
}

func (l *FeedECPCLogic) fetchRealItem(ctx context.Context, date string, creativeID int64, ecpcStatus int64, ecpcTag int64) realItem {
	redisKey := "ad-zplus:ad-creative-ecpc:" + date + ":9999:" + strconv.FormatInt(creativeID, 10) + ":" + strconv.FormatInt(ecpcStatus, 10) + ":" + strconv.FormatInt(ecpcTag, 10)
	values, err := l.Rdb.HGetAll(ctx, redisKey).Result()
	if err != nil {
		return realItem{}
	}
	view, _ := strconv.ParseInt(values["view"], 10, 64)
	pClicks, _ := strconv.ParseFloat(values["view_p_click"], 64)
	pPluginClicks, _ := strconv.ParseFloat(values["view_p_plugin_click"], 64)
	pDConvs, _ := strconv.ParseFloat(values["view_p_deep_conv"], 64)
	return realItem{
		view:          view,
		pClicks:       pClicks,
		pPluginClicks: pPluginClicks,
		pDConvs:       pDConvs,
	}
}
