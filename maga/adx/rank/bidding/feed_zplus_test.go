package bidding

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	adxItem "git.in.zhihu.com/ad-engine/tower/maga/adx/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxorder"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelItem "git.in.zhihu.com/ad-engine/tower/maga/model/item"
)

func makeBiddingFrameItem(partyID int64, bidPrice int64) *model.FrameItem {
	return makeFrameItem(partyID, adxorder.PriorityForBidding, bidPrice, 0)
}

func makeZplusItem(bidPrice int64) *model.FrameItem {
	return makeFrameItem(adxItem.PartyIDZplus, adxorder.PriorityForBidding, bidPrice, 0)
}

func makeHighPriorityItem(partyID, priority, bidPrice int64) *model.FrameItem {
	return makeFrameItem(partyID, priority, bidPrice, 0)
}

func makeFrameItem(partyID, priority, bidPrice, winnerStatus int64) *model.FrameItem {
	reqCtx := model.NewFrameRequestContext()
	item := model.NewFrameItemData(reqCtx)
	price := bidPrice
	item.SetBizItem(&modelItem.Item{
		Pandora: &adxItem.Item{
			PartyID:      partyID,
			Priority:     priority,
			BidPrice:     &price,
			WinnerStatus: winnerStatus,
		},
	})
	return item
}

func partyIDs(items []*model.FrameItem) []int64 {
	out := make([]int64, len(items))
	for i, item := range items {
		out[i] = adxItem.AdxItem(item.GetBizItem().Pandora).PartyID
	}
	return out
}

func copyItems(items []*model.FrameItem) []*model.FrameItem {
	out := make([]*model.FrameItem, len(items))
	copy(out, items)
	return out
}

func TestAdjustFeedZplusResults(t *testing.T) {
	b := &Bidding{}

	t.Run("已达标则原样返回", func(t *testing.T) {

		items := []*model.FrameItem{
			makeZplusItem(600),
			makeBiddingFrameItem(adxItem.PartyIDPlutus, 500),
			makeZplusItem(400),
			makeBiddingFrameItem(adxItem.PartyIDThird, 300),
			makeBiddingFrameItem(adxItem.PartyIDPlutus, 200),
			makeZplusItem(100),
		}
		results := copyItems(items)

		got := b.adjustFeedZplusResults(results, items, 6)

		assert.Equal(t, partyIDs(items), partyIDs(got))
		assert.Equal(t, 3, b.countZplus(got))
		assert.Same(t, results[0], got[0])
	})

	t.Run("知+自然超出配额也不裁剪", func(t *testing.T) {
		items := []*model.FrameItem{
			makeZplusItem(600),
			makeZplusItem(500),
			makeZplusItem(400),
			makeZplusItem(300),
			makeBiddingFrameItem(adxItem.PartyIDPlutus, 200),
			makeBiddingFrameItem(adxItem.PartyIDThird, 100),
			makeBiddingFrameItem(adxItem.PartyIDPlutus, 90),
		}
		results := copyItems(items[:6])

		got := b.adjustFeedZplusResults(results, items, 6)

		assert.Len(t, got, 6)
		assert.Equal(t, 4, b.countZplus(got))
		assert.Equal(t, partyIDs(items[:6]), partyIDs(got))
	})

	t.Run("高价非知+占位时用未入选知+从末尾替换", func(t *testing.T) {
		items := []*model.FrameItem{
			makeBiddingFrameItem(adxItem.PartyIDPlutus, 600),
			makeBiddingFrameItem(adxItem.PartyIDPlutus, 500),
			makeBiddingFrameItem(adxItem.PartyIDThird, 400),
			makeBiddingFrameItem(adxItem.PartyIDPlutus, 300),
			makeBiddingFrameItem(adxItem.PartyIDPlutus, 200),
			makeBiddingFrameItem(adxItem.PartyIDPlutus, 100),
			makeZplusItem(90),
			makeZplusItem(80),
			makeZplusItem(70),
		}
		results := copyItems(items[:6])

		got := b.adjustFeedZplusResults(results, items, 6)

		require.Len(t, got, 6)
		assert.Equal(t, 3, b.countZplus(got))
		assert.Equal(t, []int64{
			adxItem.PartyIDPlutus,
			adxItem.PartyIDPlutus,
			adxItem.PartyIDThird,
			adxItem.PartyIDZplus,
			adxItem.PartyIDZplus,
			adxItem.PartyIDZplus,
		}, partyIDs(got))

		assert.Same(t, items[8], got[3])
		assert.Same(t, items[7], got[4])
		assert.Same(t, items[6], got[5])
	})

	t.Run("未入选知+不足时 best-effort 有多少补多少", func(t *testing.T) {
		items := []*model.FrameItem{
			makeBiddingFrameItem(adxItem.PartyIDPlutus, 600),
			makeBiddingFrameItem(adxItem.PartyIDPlutus, 500),
			makeBiddingFrameItem(adxItem.PartyIDThird, 400),
			makeBiddingFrameItem(adxItem.PartyIDPlutus, 300),
			makeBiddingFrameItem(adxItem.PartyIDPlutus, 200),
			makeBiddingFrameItem(adxItem.PartyIDPlutus, 100),
			makeZplusItem(90),
		}
		results := copyItems(items[:6])

		got := b.adjustFeedZplusResults(results, items, 6)

		require.Len(t, got, 6)
		assert.Equal(t, 1, b.countZplus(got))
		assert.Same(t, items[6], got[5])
		assert.Equal(t, []int64{
			adxItem.PartyIDPlutus,
			adxItem.PartyIDPlutus,
			adxItem.PartyIDThird,
			adxItem.PartyIDPlutus,
			adxItem.PartyIDPlutus,
			adxItem.PartyIDZplus,
		}, partyIDs(got))
	})

	t.Run("没有未入选知+则不改动", func(t *testing.T) {
		items := []*model.FrameItem{
			makeBiddingFrameItem(adxItem.PartyIDPlutus, 600),
			makeBiddingFrameItem(adxItem.PartyIDPlutus, 500),
			makeBiddingFrameItem(adxItem.PartyIDThird, 400),
			makeBiddingFrameItem(adxItem.PartyIDPlutus, 300),
		}
		results := copyItems(items)

		got := b.adjustFeedZplusResults(results, items, 4)

		assert.Equal(t, 0, b.countZplus(got))
		assert.Equal(t, partyIDs(items), partyIDs(got))
	})

	t.Run("品牌PDB等高优先级排在前面且不可被替换", func(t *testing.T) {

		pdb := makeHighPriorityItem(adxItem.PartyIDThird, adxorder.PriorityPDB, 100)
		brand := makeHighPriorityItem(adxItem.PartyIDGlory, adxorder.PriorityGlory, 90)
		plutusHigh := makeBiddingFrameItem(adxItem.PartyIDPlutus, 80)
		plutusLow := makeBiddingFrameItem(adxItem.PartyIDPlutus, 70)
		zplus1 := makeZplusItem(60)
		zplus2 := makeZplusItem(50)
		items := []*model.FrameItem{pdb, brand, plutusHigh, plutusLow, zplus1, zplus2}
		results := []*model.FrameItem{pdb, brand, plutusHigh, plutusLow}

		got := b.adjustFeedZplusResults(results, items, 4)

		require.Len(t, got, 4)
		assert.Equal(t, 2, b.countZplus(got))

		assert.Equal(t, []int64{
			adxItem.PartyIDThird,
			adxItem.PartyIDGlory,
			adxItem.PartyIDZplus,
			adxItem.PartyIDZplus,
		}, partyIDs(got))
		assert.Same(t, pdb, got[0])
		assert.Same(t, brand, got[1])
		assert.Same(t, zplus2, got[2])
		assert.Same(t, zplus1, got[3])
	})

	t.Run("可让位槽位不足时高优先级占位导致补不满", func(t *testing.T) {

		brand := makeHighPriorityItem(adxItem.PartyIDGlory, adxorder.PriorityGlory, 100)
		plutus := makeBiddingFrameItem(adxItem.PartyIDPlutus, 80)
		zplus1 := makeZplusItem(70)
		zplus2 := makeZplusItem(60)
		items := []*model.FrameItem{brand, plutus, zplus1, zplus2}
		results := []*model.FrameItem{brand, plutus}

		got := b.adjustFeedZplusResults(results, items, 4)

		require.Len(t, got, 2)
		assert.Equal(t, 1, b.countZplus(got))
		assert.Same(t, brand, got[0])
		assert.Same(t, zplus1, got[1])
	})

	t.Run("结果全是高优先级则无法补知+", func(t *testing.T) {
		pdb := makeHighPriorityItem(adxItem.PartyIDThird, adxorder.PriorityPDB, 100)
		brand := makeHighPriorityItem(adxItem.PartyIDGlory, adxorder.PriorityGlory, 90)
		zplus := makeZplusItem(80)
		items := []*model.FrameItem{pdb, brand, zplus}
		results := []*model.FrameItem{pdb, brand}

		got := b.adjustFeedZplusResults(results, items, 2)

		assert.Equal(t, 0, b.countZplus(got))
		assert.Equal(t, []int64{adxItem.PartyIDThird, adxItem.PartyIDGlory}, partyIDs(got))
	})

	t.Run("被换下的竞价广告清除 WinnerStatus", func(t *testing.T) {
		winner := makeFrameItem(adxItem.PartyIDPlutus, adxorder.PriorityForBidding, 100, bidStatusWin)
		other := makeBiddingFrameItem(adxItem.PartyIDThird, 90)
		zplus := makeZplusItem(80)
		items := []*model.FrameItem{winner, other, zplus}
		results := []*model.FrameItem{winner, other}

		got := b.adjustFeedZplusResults(results, items, 2)

		require.Len(t, got, 2)
		assert.Same(t, winner, got[0])
		assert.Same(t, zplus, got[1])
		assert.Equal(t, int64(bidStatusWin), adxItem.AdxItem(winner.GetBizItem().Pandora).WinnerStatus)
		assert.Equal(t, int64(0), adxItem.AdxItem(other.GetBizItem().Pandora).WinnerStatus)
	})

	t.Run("已在结果中的知+不会被重复选入", func(t *testing.T) {
		zplusIn := makeZplusItem(200)
		plutus1 := makeBiddingFrameItem(adxItem.PartyIDPlutus, 150)
		plutus2 := makeBiddingFrameItem(adxItem.PartyIDPlutus, 100)
		zplusOut := makeZplusItem(50)
		items := []*model.FrameItem{zplusIn, plutus1, plutus2, zplusOut}
		results := []*model.FrameItem{zplusIn, plutus1, plutus2}

		got := b.adjustFeedZplusResults(results, items, 4)

		require.Len(t, got, 3)
		assert.Equal(t, 2, b.countZplus(got))
		assert.Same(t, zplusIn, got[0])
		assert.Same(t, zplusOut, got[2])
		assert.NotSame(t, zplusIn, got[2])
	})

	t.Run("needAdCount为奇数时按整除取配额", func(t *testing.T) {

		items := []*model.FrameItem{
			makeBiddingFrameItem(adxItem.PartyIDPlutus, 500),
			makeBiddingFrameItem(adxItem.PartyIDPlutus, 400),
			makeBiddingFrameItem(adxItem.PartyIDThird, 300),
			makeBiddingFrameItem(adxItem.PartyIDPlutus, 200),
			makeBiddingFrameItem(adxItem.PartyIDPlutus, 100),
			makeZplusItem(90),
			makeZplusItem(80),
			makeZplusItem(70),
		}
		results := copyItems(items[:5])

		got := b.adjustFeedZplusResults(results, items, 5)

		require.Len(t, got, 5)
		assert.Equal(t, 2, b.countZplus(got))
		assert.Equal(t, []int64{
			adxItem.PartyIDPlutus,
			adxItem.PartyIDPlutus,
			adxItem.PartyIDThird,
			adxItem.PartyIDZplus,
			adxItem.PartyIDZplus,
		}, partyIDs(got))
	})

	t.Run("结果中已有知+不可被替换只会换非知+", func(t *testing.T) {

		plutus1 := makeBiddingFrameItem(adxItem.PartyIDPlutus, 200)
		plutus2 := makeBiddingFrameItem(adxItem.PartyIDPlutus, 100)
		zplusIn := makeZplusItem(50)
		zplusA := makeZplusItem(40)
		zplusB := makeZplusItem(30)
		items := []*model.FrameItem{plutus1, plutus2, zplusIn, zplusA, zplusB}
		results := []*model.FrameItem{plutus1, plutus2, zplusIn}

		got := b.adjustFeedZplusResults(results, items, 6)

		require.Len(t, got, 3)
		assert.Equal(t, 3, b.countZplus(got))
		assert.Same(t, zplusIn, got[2])
		assert.Same(t, zplusB, got[0])
		assert.Same(t, zplusA, got[1])
	})

	t.Run("空结果直接返回", func(t *testing.T) {
		zplus := makeZplusItem(100)
		got := b.adjustFeedZplusResults(nil, []*model.FrameItem{zplus}, 2)
		assert.Nil(t, got)

		got = b.adjustFeedZplusResults([]*model.FrameItem{}, []*model.FrameItem{zplus}, 2)
		assert.Empty(t, got)
	})
}
