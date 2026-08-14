package bundletest

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/bundletest"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/tokendb"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"

	"github.com/chenyanchen/db"
)

type BundleTest struct {
	Ray   *tokendb.MysqlKV                `inject:"tokenKV"`
	Cache db.KV[bundletest.Key, []string] `inject:"bundletest"`
}

func (bt *BundleTest) ProcessUser(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {
	if requestCtx.GetBizContext().ZoneID != modelZone.AdZoneZhiMengFeed {
		return nil
	}
	if requestCtx.GetBizContext().ChannelID == 0 || requestCtx.GetBizContext().ThirdZoneID == "" || requestCtx.GetBizContext().BundleID == "" {
		return nil
	}

	channelTest := bt.Ray.ChannelTest()
	btp := make(map[int64][]string, len(channelTest))
	for id, tc := range channelTest {
		for _, ch := range tc.Channel {
			if ch != requestCtx.GetBizContext().ChannelID {
				continue
			}
			pool, _ := bt.Cache.Get(ctx, bundletest.Key{
				UserID:    id,
				ChannelID: ch,
				Pos:       requestCtx.GetBizContext().ThirdZoneID,
			})
			if len(pool) > 0 {
				btp[id] = pool
			}
		}
	}
	plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).Deliver.UserTestPool = btp
	return nil
}
