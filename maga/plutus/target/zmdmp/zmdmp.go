package zmdmp

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/go/base/zae"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	plutusUser "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/user"
)

const (
	redisKeyFormat  = "zm_user:user_tag:%d"
	redisFieldCrowd = "crowd"

	metricRequest       = "%s.effect_dmp.request.count"
	metricCrowdNonEmpty = "%s.effect_dmp.crowd_nonempty.count"
)

// @TYPE: user
type ZmDmp struct {
	Redis redis.Client `inject:"redis"`
}

func (z *ZmDmp) ProcessUser(
	ctx context.Context,
	_ *model.FrameRequestContext,
	user *model.FrameUser,
) error {
	statsd.Increment(fmt.Sprintf(metricRequest, zae.Service()))

	pandora := plutusUser.PlutusUser(user.GetBizUser().Pandora)
	pandora.ZmDMPCrowdIDs = nil
	if pandora.OneID <= 0 {
		return nil
	}

	key := fmt.Sprintf(redisKeyFormat, pandora.OneID)
	value, err := z.Redis.HGet(ctx, key, redisFieldCrowd).Result()
	if errors.Is(err, redis.Nil) {
		return nil
	}
	if err != nil {
		log.Errorf(ctx, "effect dmp: read crowd from ob-kv error: %v", err)
		return nil
	}

	crowdIDs, err := parseCrowdIDs(value)
	if err != nil {
		log.Errorf(ctx, "effect dmp: parse crowd field error: %v", err)
		return nil
	}
	pandora.ZmDMPCrowdIDs = crowdIDs
	if len(crowdIDs) > 0 {
		statsd.Increment(fmt.Sprintf(metricCrowdNonEmpty, zae.Service()))
	}
	return nil
}

func parseCrowdIDs(value string) (map[int64]struct{}, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil, nil
	}

	parts := strings.Split(value, ",")
	crowdIDs := make(map[int64]struct{}, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		id, err := strconv.ParseInt(part, 10, 64)
		if err != nil || id <= 0 {
			return nil, fmt.Errorf("invalid crowd id %q", part)
		}
		crowdIDs[id] = struct{}{}
	}
	return crowdIDs, nil
}
