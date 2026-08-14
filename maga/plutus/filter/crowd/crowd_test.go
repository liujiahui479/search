package crowd

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelItem "git.in.zhihu.com/ad-engine/tower/maga/model/item"
	modelUser "git.in.zhihu.com/ad-engine/tower/maga/model/user"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/tokendb"
	plutusUser "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/user"
)

func newFilterTestUser(crowdIDs ...int64) *model.FrameUser {
	crowds := make(map[int64]struct{}, len(crowdIDs))
	for _, id := range crowdIDs {
		crowds[id] = struct{}{}
	}
	user := model.NewFrameUserData()
	user.SetBizUser(&modelUser.User{Pandora: &plutusUser.User{
		ZmDMPCrowdIDs: crowds,
	}})
	return user
}

func newFilterTestItem(requestCtx *model.FrameRequestContext, adID int64) *model.FrameItem {
	item := model.NewFrameItemData(requestCtx)
	item.SetBizItem(&modelItem.Item{AdID: adID})
	return item
}

func TestFilterItemsWithoutRule(t *testing.T) {
	requestCtx := model.NewFrameRequestContext()
	items := []*model.FrameItem{
		newFilterTestItem(requestCtx, 1),
		newFilterTestItem(requestCtx, 2),
	}
	logic := &CrowdFilter{TokenKV: &tokendb.MysqlKV{}}

	got, err := logic.ProcessFilter(context.Background(), requestCtx, newFilterTestUser(1), items)
	require.NoError(t, err)
	assert.Equal(t, items, got)
}

func TestShouldKeep(t *testing.T) {
	userCrowdIDs := map[int64]struct{}{1: {}}
	tests := []struct {
		name string
		rule *tokendb.CrowdRule
		want bool
	}{
		{name: "include matched", rule: &tokendb.CrowdRule{Mode: tokendb.CrowdModeInclude, CrowdIDs: []int64{1, 2}}, want: true},
		{name: "include unmatched", rule: &tokendb.CrowdRule{Mode: tokendb.CrowdModeInclude, CrowdIDs: []int64{3}}, want: false},
		{name: "exclude matched", rule: &tokendb.CrowdRule{Mode: tokendb.CrowdModeExclude, CrowdIDs: []int64{1}}, want: false},
		{name: "exclude unmatched", rule: &tokendb.CrowdRule{Mode: tokendb.CrowdModeExclude, CrowdIDs: []int64{4}}, want: true},
	}

	cf := &CrowdFilter{}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, cf.shouldKeep(userCrowdIDs, tt.rule))
		})
	}
}
