package blackcontentdb

import (
	"context"
	"strconv"
	"time"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/thrift-go/zticket_thrift/warehouse"
)

const adLimitTopicWarehouse = 159

type RedisKV struct {
	RDB           redis.Client               `inject:"redis"`
	PRC           warehouse.WarehouseService `inject:"rpc"`
	blackContents []Key
}

func (r *RedisKV) InitKV(_ map[string]string) (any, error) {
	blackContents := r.load()
	if len(blackContents) == 0 {
		return r, nil

	}
	r.blackContents = blackContents
	go r.asyncLoad()
	return r, nil
}

func (r *RedisKV) Get(_ context.Context, key Key) (bool, error) {
	for _, item := range r.blackContents {
		if item == key {
			return true, nil
		}
	}
	return false, nil
}

func (r *RedisKV) Set(_ context.Context, _ Key, _ bool) error {
	return nil
}

func (r *RedisKV) Del(_ context.Context, _ Key) error {
	return nil
}

func (r *RedisKV) asyncLoad() {
	for {
		time.Sleep(time.Minute)
		result := r.load()
		if len(result) == 0 {
			continue
		}
		r.blackContents = result
	}
}

func (r *RedisKV) load() []Key {
	ctx := context.Background()
	topicIds := r.blackTopicIDs(ctx)
	memberIds := r.blackMemberIDs(ctx)
	zTicketTopics := r.zTicketTopic(ctx)
	blackContents := make([]Key, 0, len(topicIds)+len(zTicketTopics)+len(memberIds))
	blackContents = append(topicIds, zTicketTopics...)
	blackContents = append(blackContents, memberIds...)
	return blackContents
}

func (r *RedisKV) blackTopicIDs(ctx context.Context) []Key {
	result, _ := r.RDB.SMembers(ctx, "black_topic_ids").Result()
	keys := make([]Key, 0, len(result))
	for _, topicID := range result {
		t, err := strconv.ParseInt(topicID, 10, 64)
		if err != nil {
			log.Errorf(ctx, "blackTopicIDs() parse topicID %s failure: %s", topicID, err)
			continue
		}
		keys = append(keys, Key{TopicID: t})
	}
	return keys
}

func (r *RedisKV) blackMemberIDs(ctx context.Context) []Key {
	result, _ := r.RDB.SMembers(ctx, "black_member_ids").Result()
	keys := make([]Key, 0, len(result))
	for _, memberID := range result {
		m, err := strconv.ParseInt(memberID, 10, 64)
		if err != nil {
			log.Errorf(ctx, "blackMemberIDs() parse memberID %s failure: %s", memberID, err)
			continue
		}
		keys = append(keys, Key{ContentMemberID: m})
	}
	return keys
}

func (r *RedisKV) zTicketTopic(ctx context.Context) []Key {
	result, err := r.PRC.GetWarehouseItems(ctx, adLimitTopicWarehouse)
	if err != nil {
		statsd.Increment("ad-assigner-tower.err.ticket.rpc")
		return nil
	}
	keys := make([]Key, 0, len(result))
	for _, item := range result {
		keys = append(keys, Key{ZTicketTopicID: int64(item)})
	}
	return keys
}
