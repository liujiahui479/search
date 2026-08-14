package zplusindex

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	contentindex "git.in.zhihu.com/ad-engine/tower/maga/zplus/db/indexdb/contentIndex"
	creativeindex "git.in.zhihu.com/ad-engine/tower/maga/zplus/db/indexdb/creativeIndex"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/indexdb/indexmodel"
	targetindex "git.in.zhihu.com/ad-engine/tower/maga/zplus/db/indexdb/targetIndex"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/model/promotion"
	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"
)

type ZplusIndexUpdateLoaderFunc func(z *ZplusIndexData, cpDatas ...*indexmodel.CPData)

func ForwardIndexAllUpdateLoaderFunc(z *ZplusIndexData, cpDatas ...*indexmodel.CPData) {
	z.forwardIndex.ApplyAllCPData(cpDatas)
}

func ForwardIndexUpdateLoaderFunc(z *ZplusIndexData, cpDatas ...*indexmodel.CPData) {
	for _, cpData := range cpDatas {
		z.forwardIndex.ApplyCPData(cpData)
	}
}

func CreativeIndexAllUpdateLoaderFunc(z *ZplusIndexData, cpDatas ...*indexmodel.CPData) {
	data := make(map[int64]*indexmodel.CPData)
	for _, cpData := range cpDatas {
		if cpData == nil || cpData.IndexStatus == indexmodel.MsgTypeDel {
			continue
		}
		data[cpData.CreativeID] = cpData
	}
	z.creativeIndex.UpdateAll(data)
}

func CreativeIndexUpdateLoaderFunc(z *ZplusIndexData, cpDatas ...*indexmodel.CPData) {
	for _, cpData := range cpDatas {
		if cpData == nil {
			continue
		}

		existingData := z.creativeIndex.Get(cpData.CreativeID)
		if existingData != nil {

			if cpData.Version > existingData.Version {

				if cpData.IndexStatus == indexmodel.MsgTypeDel {
					z.creativeIndex.Del(cpData.CreativeID)
					continue
				}
				z.creativeIndex.Set(cpData.CreativeID, cpData)
			}

		} else {

			if cpData.IndexStatus == indexmodel.MsgTypeDel {
				continue
			}
			z.creativeIndex.Set(cpData.CreativeID, cpData)
		}
	}
}

func TargetIndexDataAllUpdateLoaderFunc(z *ZplusIndexData, cpDatas ...*indexmodel.CPData) {
	for _, cpData := range cpDatas {
		if cpData == nil {
			continue
		}
		if cpData.CreativePromotion == nil {
			continue
		}
		if cpData.Promotion() == nil {
			continue
		}
		if cpData.IndexStatus == indexmodel.MsgTypeDel {
			continue
		}

		if z.IsInvalidCreative(context.Background(), cpData.CreativeID, cpData.Promotion()) {
			continue
		}
		z.targetIndex.Add(uint32(cpData.CreativeID), &cpData.Promotion().Targeting)
	}
}

func TargetIndexUpdateLoaderFunc(z *ZplusIndexData, cpDatas ...*indexmodel.CPData) {
	for _, cpData := range cpDatas {
		if cpData == nil {
			continue
		}
		if cpData.CreativePromotion == nil {
			continue
		}
		if cpData.IndexStatus == indexmodel.MsgTypeDel {
			z.targetIndex.Delete(uint32(cpData.CreativeID))
			continue
		}

		if cpData.Promotion() == nil {
			continue
		}

		if z.IsInvalidCreative(context.Background(), cpData.CreativeID, cpData.Promotion()) {
			continue
		}
		z.targetIndex.Update(uint32(cpData.CreativeID), &cpData.Promotion().Targeting)
	}
}

type ZplusIndexData struct {
	initLoaders []func(z *ZplusIndexData, cpData ...*indexmodel.CPData)

	updateLoaders []func(z *ZplusIndexData, cpData ...*indexmodel.CPData)

	forwardIndex indexmodel.IndexDataChanger

	creativeIndex *creativeindex.CreativeIndexData

	targetIndex *targetindex.TargetIndexData

	invaildCreativeRd redis.Client
}

func NewZplusIndexData(loadTargeting, loadCreative bool, invaildCreativeRd redis.Client, useSnapshot bool, snapshotInterval time.Duration) *ZplusIndexData {
	indexData := &ZplusIndexData{

		forwardIndex: contentindex.NewContentIndex(useSnapshot, snapshotInterval),
	}

	if loadTargeting {
		indexData.targetIndex = targetindex.NewTargetIndexData()
	}
	if loadCreative {
		indexData.creativeIndex = creativeindex.NewCreativeIndex(useSnapshot, snapshotInterval)
	}

	indexData.invaildCreativeRd = invaildCreativeRd
	indexData.initLoaders = indexData.getLoaders()
	indexData.updateLoaders = indexData.getUpdateLoaders()

	return indexData
}

func (z *ZplusIndexData) getLoaders() []func(z *ZplusIndexData, cpData ...*indexmodel.CPData) {
	loaders := []func(z *ZplusIndexData, cpData ...*indexmodel.CPData){
		ForwardIndexAllUpdateLoaderFunc,
	}

	if z.creativeIndex != nil {
		loaders = append(loaders, CreativeIndexAllUpdateLoaderFunc)
	}

	if z.targetIndex != nil {
		loaders = append(loaders, TargetIndexDataAllUpdateLoaderFunc)
	}

	return loaders
}

func (z *ZplusIndexData) getUpdateLoaders() []func(z *ZplusIndexData, cpData ...*indexmodel.CPData) {
	loaders := []func(z *ZplusIndexData, cpData ...*indexmodel.CPData){
		ForwardIndexUpdateLoaderFunc,
	}

	if z.creativeIndex != nil {
		loaders = append(loaders, CreativeIndexUpdateLoaderFunc)
	}

	if z.targetIndex != nil {
		loaders = append(loaders, TargetIndexUpdateLoaderFunc)
	}

	return loaders
}

func (z *ZplusIndexData) ForwardIndex() indexmodel.IndexDataChanger {
	return z.forwardIndex
}

func (z *ZplusIndexData) CreativeIndex() *creativeindex.CreativeIndexData {
	return z.creativeIndex
}

func (z *ZplusIndexData) TargetIndex() *targetindex.TargetIndexData {
	return z.targetIndex
}

func (z *ZplusIndexData) UpdateAllIndex(cpData []*indexmodel.CPData) {
	var wg sync.WaitGroup
	wg.Add(len(z.initLoaders))
	for _, loader := range z.initLoaders {
		go func(loader func(z *ZplusIndexData, cpData ...*indexmodel.CPData)) {
			defer wg.Done()
			loader(z, cpData...)
		}(loader)
	}
	wg.Wait()
}

func (z *ZplusIndexData) UpdateIndex(cpData *indexmodel.CPData) {
	for _, loader := range z.updateLoaders {
		loader(z, cpData)
	}
}

const (
	invalidCreativeCpcBid  = 35
	invalidCreativeOcpxBid = 500
	invalidCreativeCost    = 1
)

func (z *ZplusIndexData) IsInvalidCreative(ctx context.Context, creativeID int64, pt *promotion.Promotion) bool {

	if pt.CostType == promotion.CostTypeCPC && pt.AdBidPrice < invalidCreativeCpcBid {
		return true
	}

	if z.invaildCreativeRd == nil {
		return false
	}

	cost, err := z.invaildCreativeRd.Get(ctx, fmt.Sprintf("zp_invalid_creative_%d", creativeID)).Float64()
	if err != nil {
		if !errors.Is(err, redis.Nil) {
			log.Errorf(ctx, "[InvalidCreativeCache] get invalid creative cache err: %v ,CreativeID:%v", err, creativeID)
		}
		return false
	}

	if cost <= invalidCreativeCost &&
		((pt.CostType == promotion.CostTypeOCPX && pt.AdOcpxPrice < invalidCreativeOcpxBid) || (pt.CostType == promotion.CostTypeCPC && pt.AdBidPrice < invalidCreativeCpcBid)) {
		return true
	}
	return false
}
