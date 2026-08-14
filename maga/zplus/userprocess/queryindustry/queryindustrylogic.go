package queryindustry

import (
	"context"
	"strings"

	"git.in.zhihu.com/go/cafe/config"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
)

type QueryIndustryLogic struct {
	*model.FrameUserLogic

	industryWordsMapping map[string]string
	keywords             []string
}

func NewQueryIndustryLogic(name string, config map[string]string) *QueryIndustryLogic {
	l := &QueryIndustryLogic{
		FrameUserLogic: model.NewFrameUserLogic(name, config),
		industryWordsMapping: map[string]string{
			"car":     "IndustryWordCar",
			"game":    "IndustryWordGame",
			"house":   "IndustryWordHouse",
			"social":  "IndustryWordSocial",
			"love":    "IndustryWordLove",
			"network": "IndustryWordNetwork",
		},
		keywords: []string{"car", "game", "house", "social", "love", "network"},
	}
	l.UserFunc = l.getQueryIndustry
	return l
}

func (r *QueryIndustryLogic) InitLogic(name string, config map[string]string) (any, error) {
	r.FrameUserLogic = model.NewFrameUserLogic(name, config)
	r.UserFunc = r.getQueryIndustry

	r.industryWordsMapping = map[string]string{
		"car":     "IndustryWordCar",
		"game":    "IndustryWordGame",
		"house":   "IndustryWordHouse",
		"social":  "IndustryWordSocial",
		"love":    "IndustryWordLove",
		"network": "IndustryWordNetwork",
	}

	r.keywords = []string{"car", "game", "house", "social", "love", "network"}
	return r, nil
}

func (r *QueryIndustryLogic) getQueryIndustry(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {
	query := zplusContext.ZplusContext2(requestCtx.GetBizContext().Pandora).Features.QueryInfo.QueryTerm
	industry := "nil"

	for _, industryWord := range r.keywords {
		appolloKey := r.industryWordsMapping[industryWord]
		str := config.GetString(appolloKey, "")
		if r.matchIndustryWords(query, str) {
			industry = industryWord
			break
		}
	}
	zplusContext.ZplusContext2(requestCtx.GetBizContext().Pandora).Industry = industry
	return nil
}

func (r *QueryIndustryLogic) matchIndustryWords(query string, l string) bool {
	splits := strings.Split(l, ",")

	for _, s := range splits {
		if s != "" && strings.Contains(query, s) {
			return true
		}
	}
	return false
}
