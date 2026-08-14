package crowd

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/tokendb"
	plutusUser "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/user"
)

// @TYPE: filter
type CrowdFilter struct {
	TokenKV *tokendb.MysqlKV `inject:"tokenKV"`
}

func (f *CrowdFilter) ProcessFilter(ctx context.Context, _ *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	pandora := plutusUser.PlutusUser(user.GetBizUser().Pandora)
	if len(items) == 0 {
		return items, nil
	}

	result := make([]*model.FrameItem, 0, len(items))
	for _, item := range items {
		rule := f.TokenKV.CrowdRule(item.GetBizItem().AdID)
		if rule == nil || f.shouldKeep(pandora.ZmDMPCrowdIDs, rule) {
			result = append(result, item)
		}
	}
	return result, nil
}

func (f *CrowdFilter) shouldKeep(userCrowdIDs map[int64]struct{}, rule *tokendb.CrowdRule) bool {
	matched := false
	for _, crowdID := range rule.CrowdIDs {
		if _, ok := userCrowdIDs[crowdID]; ok {
			matched = true
			break
		}
	}
	switch rule.Mode {
	case tokendb.CrowdModeInclude:
		return matched
	case tokendb.CrowdModeExclude:
		return !matched
	default:
		return true
	}
}
