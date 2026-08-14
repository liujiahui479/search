package datatransfer

import (
	"strconv"
	"strings"

	"git.in.zhihu.com/ad-engine/tower/maga/util/byteconv"
	"git.in.zhihu.com/ad-engine/tower/maga/util/json"
	model "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/promotion"
)

const (
	weekDayCoefficient   = 100
	hourNumPerDay        = 24
	maxDynamicTitleCount = 50

	initContentCnt = 50000
)

const (
	marshErrCount = "maga.zhiplus.index.marsh.err.count"
	dtErrCount    = "maga.zhiplus.index.data_transfer.err.count"
)

func StringToZoneBidFactor(val string) (map[int64]model.ZoneBidFactor, error) {
	var bidFactors []model.ZoneBidFactor
	if err := json.Unmarshal(byteconv.StringToBytes(val), &bidFactors); err != nil {
		return nil, err
	}

	r := make(map[int64]model.ZoneBidFactor, len(bidFactors))
	for _, b := range bidFactors {
		r[b.ZoneID] = b
	}
	return r, nil
}

func String2StringSlice(val string) ([]string, error) {
	r := make([]string, 0, 1)
	if val == "" {
		return r, nil
	}

	if err := json.Unmarshal(byteconv.StringToBytes(val), &r); err != nil {
		return r, err
	}
	return r, nil
}

func String2Int64Slice(val string) ([]int64, error) {
	r := make([]int64, 0, 1)
	if val == "" {
		return r, nil
	}

	if err := json.Unmarshal(byteconv.StringToBytes(val), &r); err != nil {
		return r, err
	}
	return r, nil
}

func StringToSearchDynamicTitle(title string) (map[int64]model.SearchDynamicTitle, error) {
	if title == "" {
		return map[int64]model.SearchDynamicTitle{}, nil
	}

	searchDynamicTitles := make([]model.SearchDynamicTitle, 0, maxDynamicTitleCount)
	err := json.Unmarshal([]byte(title), &searchDynamicTitles)
	if err != nil {
		return map[int64]model.SearchDynamicTitle{}, err
	}

	searchDts := make(map[int64]model.SearchDynamicTitle, maxDynamicTitleCount)
	for _, dt := range searchDynamicTitles {
		searchDts[dt.TitleID] = dt
	}
	return searchDts, nil
}

func StringToFeedDynamicTitle(val string) (map[int64]model.FeedDynamicTitle, error) {
	if val == "" {
		return map[int64]model.FeedDynamicTitle{}, nil
	}

	feedDynamicTitles := make([]model.FeedDynamicTitle, 0, maxDynamicTitleCount)
	if err := json.Unmarshal([]byte(val), &feedDynamicTitles); err != nil {
		return map[int64]model.FeedDynamicTitle{}, err
	}

	feedDts := make(map[int64]model.FeedDynamicTitle, maxDynamicTitleCount)
	for _, fdt := range feedDynamicTitles {
		feedDts[fdt.TitleID] = fdt
	}
	return feedDts, nil
}

func StringToTargeting(val string) (model.Targeting, error) {
	var t model.Targeting
	if err := json.Unmarshal(byteconv.StringToBytes(val), &t); err != nil {
		return model.Targeting{}, err
	}

	if len(t.Gender) > 0 {
		genderMap := make(map[int64]struct{}, len(t.Gender))
		for _, item := range t.Gender {
			genderMap[item] = struct{}{}
		}
		t.GenderMap = genderMap
	}

	if len(t.Age) > 0 {
		ageMap := make(map[int64]struct{}, len(t.Age))
		for _, item := range t.Age {
			ageMap[item] = struct{}{}
		}
		t.AgeMap = ageMap
	}

	if len(t.OS) > 0 {
		osMap := make(map[int64]struct{}, len(t.OS))
		for _, item := range t.OS {
			osMap[item] = struct{}{}
		}
		t.OSMap = osMap
	}

	if len(t.Interest) > 0 {
		interestMap := make(map[string]struct{}, len(t.Interest))
		for _, item := range t.Interest {
			interestMap[strconv.FormatInt(item, 10)] = struct{}{}
		}
		t.InterestMap = interestMap
	}

	if len(t.Time) > 0 {
		timeMap := make(map[int64]struct{}, len(t.Time)*hourNumPerDay)
		for weekDay, hours := range t.Time {
			for _, hour := range hours {
				timeMap[weekDay*weekDayCoefficient+hour] = struct{}{}
			}
		}
		t.TimeMap = timeMap
	}

	if len(t.OrientationCrowd) > 0 {
		orientationCrowdMap := make(map[string]struct{}, len(t.OrientationCrowd))
		for _, crowd := range t.OrientationCrowd {
			orientationCrowdMap[crowd] = struct{}{}
		}
		t.OrientationCrowdMap = orientationCrowdMap
	}

	if len(t.ExcludeCrowd) > 0 {
		excludeCrowdMap := make(map[string]struct{}, len(t.ExcludeCrowd))
		for _, crowd := range t.ExcludeCrowd {
			excludeCrowdMap[crowd] = struct{}{}
		}
		t.ExcludeCrowdMap = excludeCrowdMap
	}
	return t, nil
}

func StringToAreaTarget(val string) (model.AreaTarget, error) {
	var target model.TargetInfo
	var areaTarget model.AreaTarget

	if err := json.Unmarshal(byteconv.StringToBytes(val), &target); err != nil {
		return model.AreaTarget{}, err
	}
	areaTarget.Area = make(map[string]struct{})
	for _, item := range strings.Split(target.Area, ",") {
		if item != "" {
			areaTarget.Area[item] = struct{}{}
		}
	}
	areaTarget.LiveArea = make(map[string]struct{})
	for _, item := range strings.Split(target.LiveArea, ",") {
		if item != "" {
			areaTarget.LiveArea[item] = struct{}{}
		}
	}
	return areaTarget, nil
}

func StringToMaskKeyword(val string) ([]*model.MaskKeyword, error) {
	var r []*model.MaskKeyword
	if err := json.Unmarshal(byteconv.StringToBytes(val), &r); err != nil {
		return nil, err
	}
	return r, nil
}

func StringToAITitle(val string) (map[string]map[string][]model.AiTitle, error) {
	if val == "" {
		return map[string]map[string][]model.AiTitle{}, nil
	}
	var aiTitle map[string]map[string][]model.AiTitle
	if err := json.Unmarshal(byteconv.StringToBytes(val), &aiTitle); err != nil {
		return map[string]map[string][]model.AiTitle{}, err
	}
	return aiTitle, nil
}

func StringToNewAsset(val string) (model.NewAsset, error) {
	var newAsset model.NewAsset
	if err := json.Unmarshal(byteconv.StringToBytes(val), &newAsset); err != nil {
		return model.NewAsset{}, err
	}
	return newAsset, nil
}
