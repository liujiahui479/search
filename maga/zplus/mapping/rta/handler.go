package rta

import (
	"context"
	"fmt"
	"math/rand"
	"sync"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/rtadb"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/mapping/rta/contract"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/mapping/rta/zhihu"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/go/base/zae"
	"git.in.zhihu.com/go/utils"
	"github.com/chenyanchen/db"

	"golang.org/x/sync/errgroup"
)

const (
	statsdRtaReq       = "rta.req.%s.count"
	statsdRtaReqTiming = "rta.req.handle_time"
)

type Handler struct {
	zhHandler *zhihu.Handler
	frequency *Frequency
}

func NewHandler(rdb redis.Client) *Handler {
	return &Handler{
		zhHandler: zhihu.NewHandler(zhihu.NewClient()),
		frequency: NewFrequency(rdb),
	}
}

func (h *Handler) Do(ctx context.Context, param *contract.HandleParam, rtaConfigKV db.KV[int64, *rtadb.RTAInfo]) {
	if len(param.Items) == 0 {
		return
	}
	start := time.Now()
	defer func() {
		statsd.Timing(h.warpStatsd(statsdRtaReqTiming), time.Since(start))
	}()
	statsd.Increment(h.warpStatsd(fmt.Sprintf(statsdRtaReq, "start")))

	rtaAdvItems := h.getRtaAdvertiserItems(ctx, param, rtaConfigKV)
	if len(rtaAdvItems.mRtaAdvertisers) == 0 {
		return
	}

	if !h.isReqRta(param) {
		h.handleInvalidReqByDeliverRule(rtaAdvItems)
		return
	}

	checkFailed := h.checkRtaConfig(ctx, rtaAdvItems, param)
	h.handleInvalidReqByDeliverRule(checkFailed)

	handleResp := h.doRtaRequest(ctx, param, rtaAdvItems)
	h.markItemIsBidding(handleResp, rtaAdvItems)

	utils.SafelyGo(func() {
		h.setFrequency(handleResp, param)
	}, func(err error) {
		log.Errorf(ctx, "[RtaHandlerErr] set frequency err: %+v", err)
	})

	statsd.Increment(h.warpStatsd(fmt.Sprintf(statsdRtaReq, "handle_complete")))
}

func (h *Handler) getRtaAdvertiserItems(ctx context.Context, param *contract.HandleParam, rtaConfigKV db.KV[int64, *rtadb.RTAInfo]) *rtaAdvertiserData {
	mAdvertiserItems := make(map[int64]*contract.AdvertiserRtaInfoItems)
	mAdvertiserRtaInfos := make(map[int64]*rtadb.RTAInfo)

	for _, item := range param.Items {
		advertiserID := h.itemAdvertiserID(item)

		rtaInfo, err := rtaConfigKV.Get(ctx, advertiserID)
		if err != nil {
			continue
		}
		if rtaInfo == nil || advertiserID == 0 {
			continue
		}

		if advItems, ok := mAdvertiserItems[advertiserID]; ok && advItems != nil {
			advItems.Items = append(advItems.Items, item)
		} else {
			mAdvertiserItems[advertiserID] = &contract.AdvertiserRtaInfoItems{
				AdvertiserID: advertiserID,
				Items:        []*model.FrameItem{item},
			}
		}
		mAdvertiserRtaInfos[advertiserID] = rtaInfo
	}

	mRtaAdvertisers := make(map[string]*contract.RtaInfoAdvertisers)
	for advertiserID, rtaInfo := range mAdvertiserRtaInfos {
		if rtaInfo.RTAProtocol == 0 {
			continue
		}
		advItems := mAdvertiserItems[advertiserID]
		if rtaAdvs, ok := mRtaAdvertisers[rtaInfo.Token]; ok {
			rtaAdvs.AdvertisersData = append(rtaAdvs.AdvertisersData, advItems)
		} else {
			mRtaAdvertisers[rtaInfo.Token] = &contract.RtaInfoAdvertisers{
				RtaInfo:         rtaInfo,
				AdvertisersData: []*contract.AdvertiserRtaInfoItems{advItems},
				ProtocolType:    rtaInfo.RTAProtocol,
			}
		}
	}

	return &rtaAdvertiserData{mRtaAdvertisers: mRtaAdvertisers}
}

func (h *Handler) itemAdvertiserID(item *model.FrameItem) int64 {
	if item == nil {
		return 0
	}
	return zplusItem.ZplusItem3(item).Promotion.AdvertiserID
}

func (h *Handler) isReqRta(param *contract.HandleParam) bool {
	return h.zhHandler.IsReqRta(param)
}

func (h *Handler) checkRtaConfig(ctx context.Context, rtaAdvItems *rtaAdvertiserData, param *contract.HandleParam) *rtaAdvertiserData {
	param.FreqData = h.frequency.GetFrequencyByDid(ctx, param.Did)

	mRtaAdvertisersCheckPass := make(map[string]*contract.RtaInfoAdvertisers, len(rtaAdvItems.mRtaAdvertisers))
	mCheckFailedRtaAdvs := make(map[string]*contract.RtaInfoAdvertisers, len(rtaAdvItems.mRtaAdvertisers))
	for token, rtaInfoAdv := range rtaAdvItems.mRtaAdvertisers {
		if h.checkRtaExcludeZone(rtaInfoAdv.RtaInfo, param) {
			continue
		}
		if !h.checkRtaBlockRule(rtaInfoAdv.RtaInfo, param) {
			mCheckFailedRtaAdvs[token] = rtaInfoAdv
			continue
		}
		mRtaAdvertisersCheckPass[token] = rtaInfoAdv
	}
	rtaAdvItems.mRtaAdvertisers = mRtaAdvertisersCheckPass
	return &rtaAdvertiserData{mRtaAdvertisers: mCheckFailedRtaAdvs}
}

func (h *Handler) checkRtaExcludeZone(info *rtadb.RTAInfo, param *contract.HandleParam) bool {
	if info == nil {
		return true
	}
	_, ok := info.ExcludeZone[param.RequestZone]
	return ok
}

func (h *Handler) checkRtaBlockRule(info *rtadb.RTAInfo, param *contract.HandleParam) bool {
	if info == nil {
		return false
	}
	if _, ok := info.BlockZone[param.RequestZone]; ok {
		return false
	}
	if _, ok := info.BlockTime[int64(param.CurrentTime.Hour())]; ok {
		return false
	}
	if info.Frequency > 0 && !h.frequency.CheckFrequency(param.FreqData, param.CurrentTime, info) {
		return false
	}
	if rand.Intn(100) >= int(info.QpsRate) {
		return false
	}
	return true
}

func (h *Handler) doRtaRequest(ctx context.Context, param *contract.HandleParam, rtaAdvItems *rtaAdvertiserData) *sync.Map {
	if len(rtaAdvItems.mRtaAdvertisers) == 0 {
		return nil
	}
	var handleResp sync.Map
	var eg errgroup.Group
	for token, rtaAdvs := range rtaAdvItems.mRtaAdvertisers {
		tmpToken := token
		tmpRtaAdvs := rtaAdvs
		switch tmpRtaAdvs.ProtocolType {
		case rtadb.ProtocolZH:
			eg.Go(func() error {
				zhResp := h.zhHandler.Handle(ctx, param, tmpRtaAdvs)
				handleResp.Store(tmpToken, zhResp)
				return nil
			})
		default:
			log.Warnf(ctx, "[doRtaRequestErr] not support rta proto type: %d", tmpRtaAdvs.ProtocolType)
		}
	}
	_ = eg.Wait()
	return &handleResp
}

func (h *Handler) handleInvalidReqByDeliverRule(rtaAdvItems *rtaAdvertiserData) {
	for _, rtaAdvs := range rtaAdvItems.mRtaAdvertisers {
		switch rtaAdvs.ProtocolType {
		case rtadb.ProtocolZH:
			if h.zhHandler.NotAvailableDeliverRule(rtaAdvs.RtaInfo) == contract.NotAvailableDeliverNo {
				h.setItemsDeliverNo(rtaAdvs.AdvertisersData)
			}
		}
	}
}

func (h *Handler) setItemsDeliverNo(advItems []*contract.AdvertiserRtaInfoItems) {
	for _, items := range advItems {
		for _, item := range items.Items {
			zplusItem.ZplusItem3(item).SetRtaIsBidding(false)
		}
	}
}

func (h *Handler) markItemIsBidding(rtaResp *sync.Map, rtaAdvItems *rtaAdvertiserData) {
	if rtaResp == nil {
		return
	}
	rtaResp.Range(func(key, value any) bool {
		token, ok := key.(string)
		handlerResp, ok2 := value.(*contract.HandlerResponse)
		if !ok || !ok2 {
			return true
		}
		rtaAdvs, ok := rtaAdvItems.mRtaAdvertisers[token]
		if !ok {
			return true
		}
		var m map[*model.FrameItem]bool
		switch handlerResp.ProtoTyp {
		case rtadb.ProtocolZH:
			m = h.zhHandler.ParseItemIsBidding(handlerResp.HandlerResp, rtaAdvs)
		}
		h.MarkItems(m)
		return true
	})
}

func (h *Handler) setFrequency(handleResp *sync.Map, param *contract.HandleParam) {
	if handleResp == nil || param.Did == "" {
		return
	}
	freqData := param.FreqData
	if freqData == nil {
		freqData = make(map[string]map[string]int64)
	}
	hour := param.CurrentTime.Format("2006010215")
	handleResp.Range(func(key, _ any) bool {
		token, ok := key.(string)
		if !ok {
			return true
		}
		if freqData[token] == nil {
			freqData[token] = make(map[string]int64)
		}
		freqData[token][hour]++
		return true
	})
	h.frequency.SetFrequency(context.Background(), param.Did, freqData)
}

func (h *Handler) warpStatsd(metric string) string {
	return fmt.Sprintf("%s.%s", zae.Service(), metric)
}

func (h *Handler) MarkItems(m map[*model.FrameItem]bool) {
	for item, bidding := range m {
		zplusItem.ZplusItem3(item).SetRtaIsBidding(bidding)
	}
}
