package querydb

import (
	"context"
	"errors"
	"strings"
	"time"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"
	ahocorasick "github.com/BobuSumisu/aho-corasick"
)

type TopQueryKV struct {
	Client redis.Client `inject:"redis"`
	trie   *ahocorasick.Trie
}

func NewTopQueryKV(client redis.Client) *TopQueryKV {
	kv := &TopQueryKV{
		Client: client,
		trie:   ahocorasick.NewTrieBuilder().Build(),
	}

	go func() {
		for {
			kv.sync()
			time.Sleep(time.Hour)
		}
	}()

	return kv
}

func (r *TopQueryKV) InitKV(config map[string]string) (any, error) {
	r.trie = ahocorasick.NewTrieBuilder().Build()
	go func() {
		for {
			r.sync()
			time.Sleep(time.Hour)
		}
	}()
	return r, nil
}

func (r *TopQueryKV) sync() {
	ctx := context.Background()

	resp, err := r.Client.Get(ctx, "zp_search_category_words").Result()
	if err != nil && !errors.Is(err, redis.Nil) {
		log.Errorf(ctx, "[topQueryKVErr] err: %+v", err)
		return
	}

	if trie := r.generateTrie(strings.Split(resp, ",")); trie != nil {
		r.trie = trie
	}
}

func (r *TopQueryKV) generateTrie(querys []string) *ahocorasick.Trie {
	if len(querys) == 0 {
		return nil
	}

	return ahocorasick.NewTrieBuilder().AddStrings(querys).Build()
}

func (r *TopQueryKV) Get(ctx context.Context, key struct{}) (*ahocorasick.Trie, error) {
	return r.trie, nil
}

func (r *TopQueryKV) Set(ctx context.Context, key struct{}, v *ahocorasick.Trie) error {
	return nil
}

func (r *TopQueryKV) Del(ctx context.Context, key struct{}) error {
	return nil
}
