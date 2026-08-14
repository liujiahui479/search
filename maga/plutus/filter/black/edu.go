package black

import (
	"context"
	"math/rand"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
)

const (
	randSeed            = 100
	eduAgentID          = 21920
	deliverEduAgentRate = 30
)

func (b *BlackFilterLogic) isEduAgentID(agentID int64) bool {
	return eduAgentID == agentID
}

func (b *BlackFilterLogic) checkEdu(ctx context.Context, brq *BlackRequestParam, item *model.FrameItem) bool {
	agentID := plutusItem.PlutusItem(item.GetBizItem().Pandora).IndexAd.GetAgentID()
	if b.isEduAgentID(agentID) && rand.Intn(randSeed) < deliverEduAgentRate {
		return false
	}
	return true
}
