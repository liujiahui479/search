package wildcardtitlematch

import (
	"context"
	"fmt"
	"math/rand"
	"strings"

	"git.in.zhihu.com/go/base/telemetry/statsd"
	"github.com/chenyanchen/db"
	"github.com/duke-git/lancet/v2/cryptor"

	ahocorasick "github.com/BobuSumisu/aho-corasick"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelItem "git.in.zhihu.com/ad-engine/tower/maga/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/mapping"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/model/promotion"
)

const (
	wordPackTypeCommon = 1
	wordPackTypePlace  = 2
	maxCount           = 100
)

const (
	statsdWildcardTitleMatchSuccess = "zplus-engine.wildcard.title.%d.match.success.count"
)

type WildcardTitleMatcher struct {
	*mapping.Paginator
	CreativeWildcardTitleKV db.KV[int64, *promotion.CreativeWildcardTitleConf] `inject:"creativeWildcardTitleKV"`
	AreaCodeCityKV          db.KV[string, string]                              `inject:"areaCodeCityKV"`
}

func NewWildcardTitleMatcher(
	name string,
	config map[string]string,
	creativeWildcardTitleKV db.KV[int64, *promotion.CreativeWildcardTitleConf],
	areaCodeCityKV db.KV[string, string],
) *WildcardTitleMatcher {
	logic := &WildcardTitleMatcher{
		Paginator:               mapping.NewPaginator(name, config),
		CreativeWildcardTitleKV: creativeWildcardTitleKV,
		AreaCodeCityKV:          areaCodeCityKV,
	}

	logic.Func = logic.bizMapping
	return logic
}

func (m *WildcardTitleMatcher) InitLogic(name string, config map[string]string) (any, error) {
	m.Paginator = mapping.NewPaginator(name, config)
	m.Func = m.bizMapping
	return m, nil
}

func (m *WildcardTitleMatcher) bizMapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	query := zplusContext.ZplusContext3(requestCtx).Features.QueryInfo.Query
	city := m.getUserCity(ctx, user)
	for _, item := range items {
		wildcardTitleConf := m.getWildcardTitleConfByCreativeID(ctx, item.GetBizItem().CreativeID)
		if wildcardTitleConf == nil {
			continue
		}

		m.handleWildcardTitle(ctx, query, city, wildcardTitleConf, item.GetBizItem())
	}

	return items, nil
}

func (m *WildcardTitleMatcher) getUserCity(ctx context.Context, user *model.FrameUser) string {
	city, _ := m.AreaCodeCityKV.Get(ctx, user.GetBizUser().LiveArea)
	return city
}

func (m *WildcardTitleMatcher) getWildcardTitleConfByCreativeID(ctx context.Context, creativeID int64) *promotion.CreativeWildcardTitleConf {
	conf, _ := m.CreativeWildcardTitleKV.Get(ctx, creativeID)
	return conf
}

func (m *WildcardTitleMatcher) handleWildcardTitle(ctx context.Context, query, userCity string, wildcardTitleConf *promotion.CreativeWildcardTitleConf,
	item *modelItem.Item,
) {
	wildcardTitle := wildcardTitleConf.Title
	selectedWords := make([]string, 0, len(wildcardTitleConf.WordPackInfos))
	for _, wordPackInfo := range wildcardTitleConf.WordPackInfos {
		insertIndex := wordPackInfo.Index
		if insertIndex < 0 || insertIndex > len([]rune(wildcardTitle)) {
			continue
		}

		var selectedWord string
		switch wordPackInfo.Typ {
		case wordPackTypeCommon:
			selectedWord = m.handleCommonWordPack(query, wordPackInfo)
		case wordPackTypePlace:
			selectedWord = m.handlePlaceWordPack(query, userCity, wordPackInfo)
		default:
			continue
		}

		wildcardTitle = fmt.Sprintf("%s%s%s", string([]rune(wildcardTitle)[:insertIndex]), selectedWord, string([]rune(wildcardTitle)[insertIndex:]))
		selectedWords = append(selectedWords, selectedWord)
	}

	if len(selectedWords) > 0 && len([]rune(wildcardTitle)) <= maxCount {
		titleID := cryptor.Md5String(fmt.Sprintf("%d:%s", wildcardTitleConf.GlobalID, strings.Join(selectedWords, ",")))
		bizItem := zplusItem.ZplusItem2(item.Pandora)
		bizItem.GetBusiness().MatchedWildcardTitle = &promotion.MatchedWildcardTitle{
			Key:           titleID,
			Title:         wildcardTitle,
			GlobalID:      wildcardTitleConf.GlobalID,
			SelectedWords: selectedWords,
		}

		title := &zplusItem.Title{
			ID:          titleID,
			ContentDoc:  bizItem.DocID,
			QuestionID:  bizItem.Creative.QuestionID,
			Title:       wildcardTitle,
			TitleSource: zplusItem.TitleSourceWildcard,
			IsDynamic:   zplusItem.DynamicTitle,
			Relation:    &zplusItem.Relation{},
			CacheID:     titleID,
		}
		bizItem.Titles = append(bizItem.Titles, title)
		statsd.Increment(fmt.Sprintf(statsdWildcardTitleMatchSuccess, bizItem.Creative.CreativeID))
	}
}

func (m *WildcardTitleMatcher) handleCommonWordPack(query string, wordPackInfo *promotion.WildcardWordPackInfo) string {
	matchedWords := m.matchWord(query, wordPackInfo.Words)
	if len(matchedWords) == 0 {
		matchedWords = []string{wordPackInfo.DefaultWord}
	}

	randIndex := rand.Intn(len(matchedWords))
	return matchedWords[randIndex]
}

func (m *WildcardTitleMatcher) handlePlaceWordPack(query string, userCity string, wordPackInfo *promotion.WildcardWordPackInfo) string {
	matchedWords := m.matchWord(query, wordPackInfo.Words)
	if len(matchedWords) == 0 && userCity != "" {
		matchedWords = []string{userCity}
	} else if len(matchedWords) == 0 && userCity == "" {
		matchedWords = []string{wordPackInfo.DefaultWord}
	}

	randIndex := rand.Intn(len(matchedWords))
	return matchedWords[randIndex]
}

func (m *WildcardTitleMatcher) matchWord(query string, words []string) (matchedWords []string) {
	builder := ahocorasick.NewTrieBuilder().AddStrings(words).Build()
	matched := builder.MatchString(query)
	for _, matchedString := range matched {
		matchedWords = append(matchedWords, matchedString.MatchString())
	}

	return matchedWords
}
