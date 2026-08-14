package interactiontext

import (
	"context"
	"fmt"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/creativedb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/interactiondb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/mapping"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	pItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
	plutusUser "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/user"
	"git.in.zhihu.com/ad-engine/tower/maga/util/apollo"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/go/base/zae"
	"slices"
	"strings"
)

const (
	ZoneIDForFriendsText8    = 8
	ZoneIDForFriendsText1621 = 1621
	ZoneIDForFriendsText1622 = 1622

	ApolloGameIndustryIDs = "interaction_text_game_industry_ids"

	FriendsTextTemplate = "你有%d个知友也在玩"
	HotRankingText      = "热门榜 TOP5"
	PlayRankingText     = "好玩榜 TOP5"
	ChampRankingText    = "畅玩榜 TOP5"

	MetricsTextType      = "%s.interaction_text.zone_%d.interaction_text.%s"
	MetricsTextFriendNum = "%s.interaction_text.zone_%d.interaction.friend.%d"

	TextTypeFriends = "friends"
	TextTypeHot     = "hot_rank"
	TextTypePlay    = "play_rank"
	TextTypeChamp   = "champ_rank"
	TextTypeEmpty   = "empty"
)

var defaultGameIndustryIDs = []int64{100010069, 100010070, 100010071, 100010072, 100010073}

// @TYPE: mapping
type InteractionTextGenerator struct {
	*mapping.Paginator

	gameIndustryIDs *[]int64
}

func (g *InteractionTextGenerator) InitLogic(name string, config map[string]string) (any, error) {
	g.Paginator = mapping.NewPaginator(name, config)
	g.Func = g.generateText

	if err := apollo.Monitoring("application", ApolloGameIndustryIDs, apollo.ParseAsJSON[[]int64], &g.gameIndustryIDs); err != nil {
		log.Errorf(context.Background(), "monitoring game industry IDs failed: %v, using default config", err)

		g.gameIndustryIDs = &defaultGameIndustryIDs
	}

	return g, nil
}

func (g *InteractionTextGenerator) generateText(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {

	userInteractionData := plutusUser.PlutusUser(user.GetBizUser().Pandora).InteractionData
	zoneID := requestCtx.GetBizContext().ZoneID

	for _, item := range items {
		if g.shouldGenerateText(ctx, item) {
			g.processItem(ctx, userInteractionData, item, zoneID)
		}
	}

	return items, nil
}

func (g *InteractionTextGenerator) shouldGenerateText(ctx context.Context, item *model.FrameItem) bool {

	return g.isNewStyleTemplate(ctx, item) && g.isGameIndustry(ctx, item)
}

func (g *InteractionTextGenerator) processItem(ctx context.Context, userInteractionData *interactiondb.InteractionData, item *model.FrameItem, zoneID int64) {

	productUUID := plutusModel.GetIndexAd(ctx, item).GetProductUUID()
	if productUUID == 0 {
		log.Errorf(ctx, "product uuid is empty, ignore it,ad:%v", plutusModel.GetIndexAd(ctx, item).AdID)
	}

	fansPlayNum, isHotTop5, isPlayTop5, isChampTop5 := g.getProductInteractionInfo(userInteractionData, productUUID)

	interactionText := g.selectInteractionText(zoneID, fansPlayNum, isHotTop5, isPlayTop5, isChampTop5)

	plutusItem := pItem.GetPlutusItem(item)
	if plutusItem != nil {
		plutusItem.InteractionCopy = interactionText
	}

	g.reportCoreMetrics(zoneID, productUUID, fansPlayNum, interactionText)
}

func (g *InteractionTextGenerator) isNewStyleTemplate(ctx context.Context, item *model.FrameItem) bool {
	creative := plutusModel.GetIndexCreative(ctx, item)
	if creative == nil {
		return false
	}
	var templateName = creative.GetTemplateName()
	return templateName == creativedb.TemplateVerticalImage || templateName == creativedb.TemplateVerticalVideo || templateName == creativedb.TemplateVerticalImageV2 || templateName == creativedb.TemplateVerticalVideoV2
}

func (g *InteractionTextGenerator) isGameIndustry(ctx context.Context, item *model.FrameItem) bool {
	industryID := plutusModel.GetIndexAd(ctx, item).GetIndustryID()
	return g.isSupportedGameIndustry(industryID)
}

func (g *InteractionTextGenerator) isSupportedGameIndustry(industryID int64) bool {

	gameIDs := g.gameIndustryIDs
	if gameIDs == nil {
		gameIDs = &defaultGameIndustryIDs
	}

	for _, supportedID := range *gameIDs {
		if industryID == supportedID {
			return true
		}
	}
	return false
}

func (g *InteractionTextGenerator) selectInteractionText(zoneID int64, fansPlayNum int64, isHotTop5, isPlayTop5, isChampTop5 bool) string {

	if g.canShowFriendsText(zoneID, fansPlayNum) {
		return fmt.Sprintf(FriendsTextTemplate, fansPlayNum)
	}

	return g.generateRankingText(isHotTop5, isPlayTop5, isChampTop5)
}

func (g *InteractionTextGenerator) shouldShowRankingText(fansPlayNum int64) bool {
	return fansPlayNum <= 0
}

func (g *InteractionTextGenerator) canShowFriendsText(zoneID int64, fansPlayNum int64) bool {
	return slices.Contains([]int64{ZoneIDForFriendsText8, ZoneIDForFriendsText1622, ZoneIDForFriendsText1621}, zoneID) && fansPlayNum > 0
}

func (g *InteractionTextGenerator) generateRankingText(isHotTop5, isPlayTop5, isChampTop5 bool) string {

	switch {
	case isHotTop5:
		return HotRankingText
	case isPlayTop5:
		return PlayRankingText
	case isChampTop5:
		return ChampRankingText
	default:
		return ChampRankingText
	}
}

func (g *InteractionTextGenerator) getProductInteractionInfo(data *interactiondb.InteractionData, productUUID int64) (fansPlayNum int64, isHotTop5, isPlayTop5, isChampTop5 bool) {
	if data == nil {
		return 0, false, false, true
	}

	fansPlayNum = data.FansPlayNum[productUUID]

	_, isHotTop5 = data.HotTop5[productUUID]
	_, isPlayTop5 = data.PlayTop5[productUUID]

	isChampTop5 = !isHotTop5 && !isPlayTop5
	return
}

func (g *InteractionTextGenerator) reportCoreMetrics(zoneID int64, productUUID int64, fansPlayNum int64, interactionText string) {
	service := zae.Service()

	textTypeMetric := fmt.Sprintf(MetricsTextType, service, zoneID, g.getTextType(zoneID, fansPlayNum, interactionText))
	statsd.Increment(textTypeMetric)
	statsd.Increment(fmt.Sprintf(MetricsTextFriendNum, service, zoneID, fansPlayNum))
}

func (g *InteractionTextGenerator) getTextType(zoneID int64, fansPlayNum int64, interactionText string) string {

	if strings.Contains(interactionText, "知友") {
		return TextTypeFriends
	}

	switch interactionText {
	case HotRankingText:
		return TextTypeHot
	case PlayRankingText:
		return TextTypePlay
	case ChampRankingText:
		return TextTypeChamp
	default:
		return TextTypeEmpty
	}
}
