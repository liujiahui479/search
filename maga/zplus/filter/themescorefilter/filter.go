package themescorefilter

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/util/apollo"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/filter"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	"git.in.zhihu.com/go/base/telemetry/log"
)

const (
	defaultMinThemeScore = 1.0

	apolloNamespaceFollow = "follow"
	apolloKeyThemeScore   = "theme_score_config"
	abKeyVeFollowZplus    = "ad_algorithm_member:ve_follow_zone"
)

type ThemeScoreFilter struct {
	*filter.TelemetryFilter

	themeScoreConfig *map[string]float64
}

func (f *ThemeScoreFilter) InitLogic(name string, config map[string]string) (any, error) {
	f.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	if err := apollo.Monitoring(apolloNamespaceFollow, apolloKeyThemeScore, apollo.ParseAsMapStringFloat64, &f.themeScoreConfig); err != nil {
		log.Errorf(context.Background(), "monitoring %s: %v", apolloKeyThemeScore, err)
	}
	f.TelemetryFilterFunc = f.Filter
	return f, nil
}

func (f *ThemeScoreFilter) Filter(_ context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	result := make([]*model.FrameItem, 0, len(items))
	minThemeScore := f.getMinThemeScore(requestCtx)
	userThemeScores := zplusContext.ZplusContext3(requestCtx).GetUserThemeScores()
	for _, item := range items {
		contentThemeID, _ := f.getContentMaxThemeID(item)
		if userThemeScores[contentThemeID] < minThemeScore {
			continue
		}
		result = append(result, item)
	}
	return result, nil
}

func (f *ThemeScoreFilter) getMinThemeScore(requestCtx *model.FrameRequestContext) float64 {
	expValue := requestCtx.GetCommonContext().AbMap()[abKeyVeFollowZplus]
	if f.themeScoreConfig != nil {
		if minThemeScore, ok := (*f.themeScoreConfig)[expValue]; ok {
			return minThemeScore
		}
	}
	return defaultMinThemeScore
}

func (f *ThemeScoreFilter) getContentMaxThemeID(item *model.FrameItem) (int64, float64) {
	if item == nil {
		return 0, 0
	}
	metas := zplusItem.ZplusItem3(item).GetContent().GetFeatureInfo().GetContentInfo().GetTagCoreInfo().GetTheme().GetMetas()
	var (
		maxID    int64
		maxScore float64
	)
	for _, meta := range metas {
		if meta.GetId() == 0 {
			continue
		}
		if meta.GetScore() > maxScore {
			maxID = meta.GetId()
			maxScore = meta.GetScore()
		}
	}
	return maxID, maxScore
}
