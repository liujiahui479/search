package bidding

import (
	adxItem "git.in.zhihu.com/ad-engine/tower/maga/adx/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxorder"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
)

func (b *Bidding) isZplusItem(item *model.FrameItem) bool {
	return adxItem.AdxItem(item.GetBizItem().Pandora).PartyID == adxItem.PartyIDZplus
}

func (b *Bidding) isReplaceable(item *model.FrameItem) bool {
	if b.isZplusItem(item) {
		return false
	}
	return adxItem.AdxItem(item.GetBizItem().Pandora).Priority <= adxorder.PriorityForBidding
}

func (b *Bidding) countZplus(items []*model.FrameItem) int {
	count := 0
	for _, item := range items {
		if b.isZplusItem(item) {
			count++
		}
	}
	return count
}

func (b *Bidding) adjustFeedZplusResults(results, allItems []*model.FrameItem, needAdCount int) []*model.FrameItem {
	deficit := needAdCount/2 - b.countZplus(results)
	if deficit <= 0 {
		return results
	}

	inResult := make(map[*model.FrameItem]struct{}, len(results))
	for _, item := range results {
		inResult[item] = struct{}{}
	}

	extraZplus := make([]*model.FrameItem, 0, deficit)
	for _, item := range allItems {
		if _, picked := inResult[item]; picked || !b.isZplusItem(item) {
			continue
		}
		if extraZplus = append(extraZplus, item); len(extraZplus) >= deficit {
			break
		}
	}
	if len(extraZplus) == 0 {
		return results
	}

	filled := 0
	for i := len(results) - 1; i >= 0 && filled < len(extraZplus); i-- {
		if !b.isReplaceable(results[i]) {
			continue
		}
		adxItem.AdxItem(results[i].GetBizItem().Pandora).WinnerStatus = 0
		results[i] = extraZplus[filled]
		filled++
	}
	return results
}
