package interaction

import (
	"context"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/model/zone"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/interactiondb"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusUser "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/user"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/target"

	"git.in.zhihu.com/go/base/telemetry/log"
)

// @TYPE: user
type InteractionDataLogic struct {
	*target.Logger

	InteractionKV *interactiondb.RedisKV `inject:"interactionKV"`
}

func (c *InteractionDataLogic) InitLogic(name string, config map[string]string) (any, error) {
	c.Logger = target.NewLogger(name, config)
	c.LogFunc = c.fetchInteractionData
	return c, nil
}

func (c *InteractionDataLogic) fetchInteractionData(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {
	memberID := plutusModel.GetMemberID(ctx, user)

	if zone.IsSpecialZone(requestCtx.GetBizContext().ZoneID) || memberID == 0 {
		return nil
	}

	if c.InteractionKV == nil {
		log.Errorf(ctx, "interaction KV is nil")
		return nil
	}

	interactionData, err := c.InteractionKV.GetUserInteractionData(ctx, memberID)
	if err != nil {
		log.Errorf(ctx, "get user interaction data error for member %d: %v", memberID, err)
		return err
	}

	plutusUser.PlutusUser(user.GetBizUser().Pandora).InteractionData = interactionData

	log.Debugf(ctx, "interaction data fetched for member %d: fans_count=%d, hot_top5_count=%d, play_top5_count=%d",
		memberID, len(interactionData.FansPlayNum), len(interactionData.HotTop5), len(interactionData.PlayTop5))

	return nil
}
