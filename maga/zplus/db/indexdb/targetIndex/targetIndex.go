package targetindex

import (
	bitmapindex "git.in.zhihu.com/ad-engine/tower/maga/zplus/db/indexdb/bitmapIndex"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/model/promotion"
)

type TargetIndexData struct {
	areaIndex *bitmapindex.BitmapIndexData[string]

	liveAreaIndex *bitmapindex.BitmapIndexData[string]

	genderIndex *bitmapindex.BitmapIndexData[int64]

	ageIndex *bitmapindex.BitmapIndexData[int64]

	osIndex *bitmapindex.BitmapIndexData[int64]

	interestIndex *bitmapindex.BitmapIndexData[int64]

	crowdIndex *bitmapindex.BitmapIndexData[string]

	excludeCrowdIndex *bitmapindex.BitmapIndexData[string]

	timeIndex *bitmapindex.BitmapIndexData[uint32]

	zoneIDIndex *bitmapindex.BitmapIndexData[int64]

	servingLevelIndex *bitmapindex.BitmapIndexData[promotion.ServingLevel]
}

func NewTargetIndexData() *TargetIndexData {
	return &TargetIndexData{
		areaIndex:         bitmapindex.NewBitmapIndexData[string](),
		liveAreaIndex:     bitmapindex.NewBitmapIndexData[string](),
		genderIndex:       bitmapindex.NewBitmapIndexData[int64](),
		ageIndex:          bitmapindex.NewBitmapIndexData[int64](),
		osIndex:           bitmapindex.NewBitmapIndexData[int64](),
		interestIndex:     bitmapindex.NewBitmapIndexData[int64](),
		crowdIndex:        bitmapindex.NewBitmapIndexData[string](),
		excludeCrowdIndex: bitmapindex.NewBitmapIndexData[string](),
		timeIndex:         bitmapindex.NewBitmapIndexData[uint32](),
		zoneIDIndex:       bitmapindex.NewBitmapIndexData[int64](),
		servingLevelIndex: bitmapindex.NewBitmapIndexData[promotion.ServingLevel](),
	}
}

func (t *TargetIndexData) Add(id uint32, targeting *promotion.Targeting) {
	t.areaIndex.Add(id, mapKeys(targeting.AreaMap)...)
	t.liveAreaIndex.Add(id, mapKeys(targeting.LiveAreaMap)...)
	t.genderIndex.Add(id, targeting.Gender...)
	t.ageIndex.Add(id, targeting.Age...)
	t.osIndex.Add(id, targeting.OS...)
	t.interestIndex.Add(id, targeting.Interest...)
	t.crowdIndex.Add(id, targeting.OrientationCrowd...)
	t.excludeCrowdIndex.Add(id, targeting.ExcludeCrowd...)

	if targeting.IntelligentTimeStatus != 1 {
		t.timeIndex.Add(id, convertTime(targeting.Time).Flat()...)
	} else {
		t.timeIndex.Add(id)
	}
	t.zoneIDIndex.Add(id, targeting.ZoneIDs...)
	t.servingLevelIndex.Add(id, targeting.ServingLevel...)
}

func (t *TargetIndexData) Search(targeting *promotion.Targeting) []uint32 {
	res := t.areaIndex.Search(mapKeys(targeting.AreaMap)...)
	res.And(t.liveAreaIndex.Search(mapKeys(targeting.LiveAreaMap)...))
	res.And(t.genderIndex.Search(targeting.Gender...))
	res.And(t.ageIndex.Search(targeting.Age...))
	res.And(t.osIndex.Search(targeting.OS...))
	res.And(t.interestIndex.Search(targeting.Interest...))
	res.And(t.crowdIndex.Search(targeting.OrientationCrowd...))
	res.AndNot(t.excludeCrowdIndex.SearchFromConditional(targeting.ExcludeCrowd...))
	res.And(t.timeIndex.Search(convertTime(targeting.Time).Flat()...))
	res.And(t.zoneIDIndex.Search(targeting.ZoneIDs...))
	res.And(t.servingLevelIndex.Search(targeting.ServingLevel...))
	return res.ToArray()
}

func (t *TargetIndexData) Update(id uint32, targeting *promotion.Targeting) {
	t.areaIndex.Update(id, mapKeys(targeting.AreaMap)...)
	t.liveAreaIndex.Update(id, mapKeys(targeting.LiveAreaMap)...)
	t.genderIndex.Update(id, targeting.Gender...)
	t.ageIndex.Update(id, targeting.Age...)
	t.osIndex.Update(id, targeting.OS...)
	t.interestIndex.Update(id, targeting.Interest...)
	t.crowdIndex.Update(id, targeting.OrientationCrowd...)
	t.excludeCrowdIndex.Update(id, targeting.ExcludeCrowd...)

	if targeting.IntelligentTimeStatus != 1 {
		t.timeIndex.Update(id, convertTime(targeting.Time).Flat()...)
	} else {
		t.timeIndex.Update(id)
	}
	t.zoneIDIndex.Update(id, targeting.ZoneIDs...)
	t.servingLevelIndex.Update(id, targeting.ServingLevel...)
}

func (t *TargetIndexData) Delete(id uint32) {
	t.ageIndex.Remove(id)
	t.liveAreaIndex.Remove(id)
	t.genderIndex.Remove(id)
	t.ageIndex.Remove(id)
	t.osIndex.Remove(id)
	t.interestIndex.Remove(id)
	t.crowdIndex.Remove(id)
	t.excludeCrowdIndex.Remove(id)
	t.timeIndex.Remove(id)
	t.zoneIDIndex.Remove(id)
	t.servingLevelIndex.Remove(id)
}

func mapKeys[K comparable, V any](values map[K]V) []K {
	keys := make([]K, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	return keys
}

func convertTime(time map[int64][]int64) WeekdayHour {
	result := WeekdayHour{}
	for weekday, hours := range time {
		for _, hour := range hours {
			result[weekday%7] |= 1 << hour
		}
	}
	return result
}
