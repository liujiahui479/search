package contenttagdb

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/one-rpc-go/grpc-tag-core/tag_core"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/util/slices"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
)

type asyncKV struct {
	contentIDKV db.KV[struct{}, []model.FrameUniqueID]

	contentTagBatchKV db.BatchKV[model.FrameUniqueID, *tag_core.ObjectProfile]

	tags map[model.FrameUniqueID]*tag_core.ObjectProfile
}

func NewAsyncKV(
	contentIDKV db.KV[struct{}, []model.FrameUniqueID],
	contentTagBatchKV db.BatchKV[model.FrameUniqueID, *tag_core.ObjectProfile],
) (*asyncKV, error) {
	store := &asyncKV{
		contentIDKV:       contentIDKV,
		contentTagBatchKV: contentTagBatchKV,
	}
	if err := store.load(); err != nil {
		return nil, fmt.Errorf("load content id failed: %w", err)
	}
	return store, store.Start(context.Background())
}

func (s *asyncKV) Start(ctx context.Context) error {
	const interval = time.Hour
	go func() {
		for {
			time.Sleep(interval + time.Duration(rand.Intn(int(interval))))
			if err := s.load(); err != nil { //nolint:contextcheck // 每次加载使用独立的 context
				log.Errorf(ctx, "load content id failed: %v", err)
				continue
			}
		}
	}()
	return nil
}

func (s *asyncKV) load() error {
	ctx, cancel := context.WithTimeout(context.Background(), time.Hour)
	defer cancel()

	tags, err := s.get(ctx)
	if err != nil {
		return fmt.Errorf("get tags: %w", err)
	}

	s.tags = tags
	return nil
}

func (s *asyncKV) Get(ctx context.Context, id model.FrameUniqueID) (*tag_core.ObjectProfile, error) {
	tag, ok := s.tags[id]
	if !ok {
		return nil, db.ErrNotFound
	}
	return tag, nil
}

const pageSize = 1 << 9

func (s *asyncKV) get(ctx context.Context) (map[model.FrameUniqueID]*tag_core.ObjectProfile, error) {
	ids, err := s.contentIDKV.Get(ctx, struct{}{})
	if err != nil {
		return nil, fmt.Errorf("get content ids: %w", err)
	}

	result := make(map[model.FrameUniqueID]*tag_core.ObjectProfile, len(ids))

	slice := slices.Paginate(ids, pageSize)
	for _, ids := range slice {
		tags, err := s.contentTagBatchKV.Get(ctx, ids)
		if err != nil {
			return nil, fmt.Errorf("get tags: %w", err)
		}

		for id, tag := range tags {
			result[id] = tag
		}
	}

	return result, nil
}

func (s *asyncKV) Set(ctx context.Context, id model.FrameUniqueID, tag *tag_core.ObjectProfile) error {
	return nil
}

func (s *asyncKV) Del(ctx context.Context, id model.FrameUniqueID) error {
	return nil
}
