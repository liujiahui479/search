package trackdatadb

import (
	"context"
	"fmt"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/util/json"
	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"

	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
)

const (
	keyPrefix = "ad:deliver:track"
	ttl       = 10 * time.Minute
)

type TrackDataField struct {
	Name  string
	Value func() string
}

type TrackDataTarget struct {
	SessionID string
	Item      *plutusItem.Item
}

type TrackDataWriter struct {
	Client redis.Client `inject:"deliver_log"`
}

func (w *TrackDataWriter) WriteBatch(ctx context.Context, targets []TrackDataTarget,
	userFields []TrackDataField,
	buildCreativeFields func(item *plutusItem.Item) []TrackDataField) error {

	pipe := w.Client.Pipeline()
	userVal := w.buildFieldJSON(userFields)
	for _, t := range targets {
		if t.Item == nil {
			continue
		}
		key := fmt.Sprintf("%s:%s", keyPrefix, t.SessionID)
		creativeVal := w.buildFieldJSON(buildCreativeFields(t.Item))
		if creativeVal != "" {
			pipe.HSet(ctx, key, "creative", creativeVal)
		}
		if userVal != "" {
			pipe.HSet(ctx, key, "user", userVal)
		}
		pipe.Expire(ctx, key, ttl)
	}

	cmds, err := pipe.Exec(ctx)
	if err != nil {
		statsd.Increment("plutus_adserver.track_data.write_error.count")
		log.Errorf(ctx, "[TrackDataWriter] batch exec error: targets=%d err=%v", len(targets), err)
		for i, cmd := range cmds {
			if cmd.Err() != nil {
				log.Errorf(ctx, "[TrackDataWriter] cmd[%d] error: %v", i, cmd.Err())
			}
		}
		return err
	}
	return nil
}

func (w *TrackDataWriter) buildFieldJSON(fields []TrackDataField) string {
	if len(fields) == 0 {
		return ""
	}
	m := make(map[string]string, len(fields))
	for _, f := range fields {
		m[f.Name] = f.Value()
	}
	b, _ := json.Marshal(m)
	return string(b)
}
