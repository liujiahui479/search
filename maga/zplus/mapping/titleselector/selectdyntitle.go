package titleselector

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/mapping"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	"git.in.zhihu.com/go/base/telemetry/statsd"
)

type TitleSelector struct {
	*mapping.Paginator

	OriginalTitleOnly bool `inject:"OriginalTitleOnly"`
}

func (r *TitleSelector) InitLogic(name string, config map[string]string) (any, error) {
	r.Paginator = mapping.NewPaginator(name, config)
	r.Func = r._select
	return r, nil
}

func NewTitleSelector(name string, config map[string]string, originalTitleOnly bool) *TitleSelector {
	logic := &TitleSelector{
		Paginator:         mapping.NewPaginator(name, config),
		OriginalTitleOnly: originalTitleOnly,
	}
	logic.Func = logic._select
	return logic
}

func (r *TitleSelector) _select(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	for _, item := range items {
		bizItem := zplusItem.ZplusItem3(item)
		originalTitle := bizItem.OriginalTitle

		statsd.Count("zplus-engine.dynamic_title.request", 1)
		if len(bizItem.Titles) == 0 {
			bizItem.Title = originalTitle
		} else {
			bizItem.Title = bizItem.Titles[0]
			statsd.Count(fmt.Sprintf("zplus-engine.dynamic_title.%d.hit", bizItem.Title.TitleSource), 1)
		}
		if bizItem.Title.Title == originalTitle.Title {
			bizItem.Title.IsDynamic = 0
		} else {
			bizItem.Title.IsDynamic = 1
		}
		bizItem.Title.ContentDoc = bizItem.DocID
	}
	return items, nil
}

func (r *TitleSelector) getTitle(dts []*zplusItem.Title, usedTitles map[string]struct{}) (*zplusItem.Title, int) {
	msDT := NewMaxScoreDT()
	for _, dt := range dts {
		if msDT.IsGt(dt.Relation.RelationScore) {
			continue
		}

		if _, ok := usedTitles[dt.Title]; ok {
			continue
		}

		msDT.CompareGT(dt.Relation.RelationScore, dt)
		if dt.IsDynamic == 0 {
			msDT.SetHasOriginTitle(true)
		}
	}

	selectType := r.getSelectTypeAndStatsd(msDT)
	if selectType == selectDynamicTitleTypeNull {
		return nil, selectType
	}

	return msDT.GetResult().(*zplusItem.Title), selectType
}

func (r *TitleSelector) getSelectTypeAndStatsd(msDT *MaxScoreDT) int {
	var selectType int = selectDynamicTitleTypeDefault

	if msDT.GetResult() == nil || msDT.GetRepeatedCount() == 0 {
		return selectDynamicTitleTypeNull
	}
	if !msDT.GetHasOriginTitle() {
		selectType = selectDynamicTitleTypeDT
	}
	if msDT.GetRepeatedCount() > 1 {
		if msDT.GetMaxScore() == 0 {
			statsd.Increment(fmt.Sprintf(statsdSearchRelateRepeatCnt, "zero"))
		} else {
			statsd.Increment(fmt.Sprintf(statsdSearchRelateRepeatCnt, "nozero"))
		}

		if msDT.GetResult().(*zplusItem.Title).IsDynamic == 0 {
			selectType = selectDynamicTitleRandomDeliverOriginTitle
		} else {
			selectType = selectDynamicTitleRandomDeliverDT
		}
	}

	return selectType
}

func VersionCompare(currentVersion, standardVeriosn string) bool {
	current := strings.Split(currentVersion, ".")
	standard := strings.Split(standardVeriosn, ".")
	cLen := len(current)
	sLen := len(standard)
	for i := 0; i < cLen && i < sLen; i++ {
		c, ec := strconv.Atoi(current[i])
		s, es := strconv.Atoi(standard[i])
		if ec != nil || es != nil {
			if current[i] != standard[i] {
				return current[i] > standard[i]
			}
		} else if c != s {
			return c > s
		}
	}
	if cLen == sLen {
		return true
	}
	for i := cLen; i < sLen; i++ {
		if value, e := strconv.Atoi(standard[i]); e != nil || value != 0 {
			return false
		}
	}
	return true
}

const (
	statsdSearchDtPluginCtrZeroErr   = "zplus_engine.search.dt.plugin.ctr.zero.count"
	statsdSearchDtPluginCtrFilter    = "zplus_engine.search.dt.plugin.ctr.filter.%s.%d.count"
	statsdSearchRelateRepeatCnt      = "zplus_engine.search_relate.score.reapeat.%s.count"
	statsdSearhRelateDtCount         = "zplus_engine.search_relate.dt.count"
	statsdSearchRelateTitleTypeCount = "zplus_engine.search_relate.title_type.%d.count"
	statsdExperimentZpFanzhuan       = "zplus_engine.experiment.zp_fanzhuan.%d.%s.count"
)

const (
	selectDynamicTitleTypeDefault              = 0
	selectDynamicTitleTypeDT                   = 1
	selectDynamicTitleRandomDeliverDT          = 2
	selectDynamicTitleRandomDeliverOriginTitle = 4

	selectDynamicTitleTypeNull = 5
)

const (
	minDynamicAppVersion = "8.32.0"
	headerXAppVersion    = "x-app-version"
)
