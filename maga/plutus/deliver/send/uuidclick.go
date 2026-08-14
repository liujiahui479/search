package send

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"
)

const uuidClickRetentionSeconds int64 = 48 * 3600

func (sd *Send) writeUUIDClick(tm time.Time, msg *Message) {
	timestamp := tm.Unix()
	members := make([]*redis.Z, 0, len(msg.CreativeMsg))
	for _, creative := range msg.CreativeMsg {
		if creative.Click == 1 {
			members = append(members, &redis.Z{Score: float64(timestamp), Member: creative.ProductUUID})
		}
	}
	if len(members) == 0 {
		return
	}

	userID := sd.getFreqUserID(msg)
	if userID == "" {
		return
	}

	key := fmt.Sprintf("ad-effect:click:uuid:%s", userID)
	ctx := context.Background()

	_, e := sd.Redis.Pipelined(ctx, func(pipe redis.Pipeliner) error {
		pipe.ZAdd(ctx, key, members...)
		pipe.Expire(ctx, key, time.Duration(uuidClickRetentionSeconds)*time.Second)
		pipe.ZRemRangeByScore(ctx, key, "0", strconv.FormatInt(timestamp-uuidClickRetentionSeconds, 10))

		return nil
	})

	if e != nil {
		log.Errorf(ctx, "writeUUIDClick error[%s]%s", key, e.Error())
	}
}

func (sd *Send) getFreqUserID(msg *Message) string {
	req := msg.RequestMsg
	if req.MemberID != "" && req.MemberID != "0" {
		return req.MemberID
	}
	if req.OneID != "" && req.OneID != "0" {
		return req.OneID
	}
	return req.UserTrackID
}
