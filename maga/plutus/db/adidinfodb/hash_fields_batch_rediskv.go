package adidinfodb

import (
	"context"
	"fmt"
	"strings"

	"git.in.zhihu.com/ad-engine/tower/maga/util/cache"
	"git.in.zhihu.com/go/base/redis"
)

const defaultHashFieldsBatchPageSize = 100

type HashFieldsBatchRedisKV struct {
	Redis    redis.Client `inject:"Redis"`
	Cache    cache.Cache  `inject:"cache"`
	Fields   string       `inject:"fields"`
	PageSize int          `inject:"pageSize"`

	fields []string
}

func (r *HashFieldsBatchRedisKV) InitKV(map[string]string) (any, error) {
	fields := parseFields(r.Fields)
	if len(fields) == 0 {
		return nil, fmt.Errorf("adidinfodb.HashFieldsBatchRedisKV requires non-empty fields")
	}
	r.fields = fields

	if r.PageSize <= 0 {
		r.PageSize = defaultHashFieldsBatchPageSize
	}

	if r.Cache.Capacity > 0 {
		return cache.NewBatchCache[string, map[string]string](r.Cache, r)
	}
	return r, nil
}

func (r *HashFieldsBatchRedisKV) Get(ctx context.Context, redisKeys []string) (map[string]map[string]string, error) {
	uniqKeys := uniqueNonEmptyStrings(redisKeys)
	if len(uniqKeys) == 0 {
		return map[string]map[string]string{}, nil
	}
	if len(r.fields) == 0 {
		return nil, fmt.Errorf("adidinfodb.HashFieldsBatchRedisKV fields is empty")
	}

	result := make(map[string]map[string]string, len(uniqKeys))
	pageSize := r.PageSize
	if pageSize <= 0 {
		pageSize = defaultHashFieldsBatchPageSize
	}

	for start := 0; start < len(uniqKeys); start += pageSize {
		end := start + pageSize
		if end > len(uniqKeys) {
			end = len(uniqKeys)
		}
		if err := r.getPage(ctx, uniqKeys[start:end], result); err != nil {
			return nil, err
		}
	}
	return result, nil
}

func (r *HashFieldsBatchRedisKV) getPage(ctx context.Context, redisKeys []string, result map[string]map[string]string) error {
	cmds := make([]*redis.SliceCmd, 0, len(redisKeys))
	_, err := r.Redis.Pipelined(ctx, func(p redis.Pipeliner) error {
		for _, key := range redisKeys {
			cmds = append(cmds, p.HMGet(ctx, key, r.fields...))
		}
		return nil
	})
	if err != nil {
		return err
	}

	for i, key := range redisKeys {
		if i >= len(cmds) {
			break
		}
		values, err := cmds[i].Result()
		if err != nil {
			return err
		}
		result[key] = r.parseValues(values)
	}
	return nil
}

func (r *HashFieldsBatchRedisKV) parseValues(values []interface{}) map[string]string {
	fields := make(map[string]string, len(r.fields))
	for idx, value := range values {
		if idx >= len(r.fields) || value == nil {
			continue
		}
		str, ok := value.(string)
		if !ok || str == "" {
			continue
		}
		fields[r.fields[idx]] = str
	}
	if len(fields) == 0 {
		return nil
	}
	return fields
}

func (r *HashFieldsBatchRedisKV) Set(context.Context, map[string]map[string]string) error {
	return fmt.Errorf("adidinfodb.HashFieldsBatchRedisKV Set is not supported")
}

func (r *HashFieldsBatchRedisKV) Del(context.Context, []string) error {
	return fmt.Errorf("adidinfodb.HashFieldsBatchRedisKV Del is not supported")
}

func parseFields(raw string) []string {
	parts := strings.Split(raw, ",")
	fields := make([]string, 0, len(parts))
	seen := make(map[string]struct{}, len(parts))
	for _, part := range parts {
		field := strings.TrimSpace(part)
		if field == "" {
			continue
		}
		if _, ok := seen[field]; ok {
			continue
		}
		seen[field] = struct{}{}
		fields = append(fields, field)
	}
	return fields
}

func uniqueNonEmptyStrings(values []string) []string {
	seen := make(map[string]struct{}, len(values))
	uniq := make([]string, 0, len(values))
	for _, value := range values {
		if value == "" {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		uniq = append(uniq, value)
	}
	return uniq
}
