package crossfeature

import (
	"context"
	"fmt"
	"sort"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"

	"git.in.zhihu.com/pb-go/feature-schema-proto/feature"

	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/util"
)

type CrossFeature struct {
	*model.FrameMappingLogic
	ttype string
}

func NewCrossFeature(name string, config map[string]string, actionType string) *CrossFeature {
	l := &CrossFeature{
		FrameMappingLogic: model.NewFrameMappingLogic(name, config),
		ttype:             actionType,
	}
	l.MappingFunc = l.Mapping
	return l
}

func (m *CrossFeature) Mapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	userFeatureRaw, _ := user.DataMap().GetMap(ctx, plutusModel.Feature)
	userFeature, ok := userFeatureRaw.(*feature.UserInfo)
	if !ok || userFeature == nil {
		userFeature = &feature.UserInfo{}
	}

	limit := 3

	type aa struct {
		id    int64
		score float64
	}

	profileList := make([]aa, 0, 10)
	scoreLimit := 0.7
	switch m.ttype {
	case "text_theme_short_term_product_name_cross":
		for _, v := range userFeature.GetTagCoreInfo().GetTextThemeShortTerm().GetMetas() {
			if v.GetId() != 0 {
				if v.GetScore() < scoreLimit {
					continue
				}
				profileList = append(profileList, aa{
					id:    v.GetId(),
					score: v.GetScore(),
				})
			}
		}
	case "text_theme_long_term_product_name_cross":
		for _, v := range userFeature.GetTagCoreInfo().GetTextThemeLongTerm().GetMetas() {
			if v.GetId() != 0 {
				if v.GetScore() < scoreLimit {
					continue
				}
				profileList = append(profileList, aa{
					id:    v.GetId(),
					score: v.GetScore(),
				})
			}
		}
	case "text_bayes_second_realtime_product_name_cross":
		for _, v := range userFeature.GetTagCoreInfo().GetTextBayesSecondRealtime().GetMetas() {
			if v.GetId() != 0 {
				if v.GetScore() < scoreLimit {
					continue
				}
				profileList = append(profileList, aa{
					id:    v.GetId(),
					score: v.GetScore(),
				})
			}
		}
	case "text_bayes_first_realtime_product_name_cross":
		for _, v := range userFeature.GetTagCoreInfo().GetTextBayesFirstRealtime().GetMetas() {
			if v.GetId() != 0 {
				if v.GetScore() < scoreLimit {
					continue
				}
				profileList = append(profileList, aa{
					id:    v.GetId(),
					score: v.GetScore(),
				})
			}
		}
	case "text_bayes_second_short_term_product_name_cross":
		for _, v := range userFeature.GetTagCoreInfo().GetTextBayesSecondShortTerm().GetMetas() {
			if v.GetId() != 0 {
				if v.GetScore() < scoreLimit {
					continue
				}
				profileList = append(profileList, aa{
					id:    v.GetId(),
					score: v.GetScore(),
				})
			}
		}
	case "text_bayes_first_short_term_product_name_cross":
		for _, v := range userFeature.GetTagCoreInfo().GetTextBayesFirstShortTerm().GetMetas() {
			if v.GetId() != 0 {
				if v.GetScore() < scoreLimit {
					continue
				}
				profileList = append(profileList, aa{
					id:    v.GetId(),
					score: v.GetScore(),
				})
			}
		}
	case "text_bayes_second_long_term_product_name_cross":
		for _, v := range userFeature.GetTagCoreInfo().GetTextBayesSecondLongTerm().GetMetas() {
			if v.GetId() != 0 {
				if v.GetScore() < scoreLimit {
					continue
				}
				profileList = append(profileList, aa{
					id:    v.GetId(),
					score: v.GetScore(),
				})
			}
		}
	case "text_bayes_first_long_term_product_name_cross":
		for _, v := range userFeature.GetTagCoreInfo().GetTextBayesFirstLongTerm().GetMetas() {
			if v.GetId() != 0 {
				if v.GetScore() < scoreLimit {
					continue
				}
				profileList = append(profileList, aa{
					id:    v.GetId(),
					score: v.GetScore(),
				})
			}
		}
	case "text_interest_word_short_term_product_name_cross":
		for _, v := range userFeature.GetTagCoreInfo().GetTextInterestWordShortTerm().GetMetas() {
			if v.GetId() != 0 {
				if v.GetScore() < scoreLimit {
					continue
				}
				profileList = append(profileList, aa{
					id:    v.GetId(),
					score: v.GetScore(),
				})
			}
		}
	case "text_interest_word_long_term_product_name_cross":
		for _, v := range userFeature.GetTagCoreInfo().GetTextInterestWordLongTerm().GetMetas() {
			if v.GetId() != 0 {
				if v.GetScore() < scoreLimit {
					continue
				}
				profileList = append(profileList, aa{
					id:    v.GetId(),
					score: v.GetScore(),
				})
			}
		}
	}
	sort.Slice(profileList, func(i, j int) bool {
		return profileList[i].score > profileList[j].score
	})
	if len(profileList) > limit {
		profileList = profileList[:limit]
	}

	for _, item := range items {
		productName := util.GetProductNameString(ctx, item)
		feature := make([]string, 0, limit)
		for _, a := range profileList {
			feature = append(feature, fmt.Sprintf("%s_%d", productName, a.id))
		}
		item.SetMap(ctx, m.ttype, feature)
	}
	return nil
}
