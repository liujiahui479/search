package contenttagdb

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/one-rpc-go/grpc-tag-core/tag_core"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/util/slices"
)

type AsyncBatchKV struct {
	ContentIDKV db.KV[struct{}, []model.FrameUniqueID] `inject:"contentIDKV"`

	ContentTagBatchKV db.BatchKV[model.FrameUniqueID, *tag_core.ObjectProfile] `inject:"sourse"`

	tags map[model.FrameUniqueID]*tag_core.ObjectProfile
}

func NewAsyncBatchKV(
	contentIDKV db.KV[struct{}, []model.FrameUniqueID],
	contentTagBatchKV db.BatchKV[model.FrameUniqueID, *tag_core.ObjectProfile],
) (*AsyncBatchKV, error) {
	store := &AsyncBatchKV{
		ContentIDKV:       contentIDKV,
		ContentTagBatchKV: contentTagBatchKV,
	}
	if err := store.load(); err != nil {
		return nil, fmt.Errorf("load content id failed: %w", err)
	}
	return store, store.Start(context.Background())
}

func (s *AsyncBatchKV) InitKV(config map[string]string) (any, error) {
	return s, s.Start(context.Background())
}

func (s *AsyncBatchKV) Start(ctx context.Context) error {
	const interval = time.Hour
	go func() {
		for {
			if err := s.load(); err != nil { //nolint:contextcheck // 每次加载使用独立的 context
				log.Errorf(ctx, "load content id failed: %v", err)
				time.Sleep(time.Minute)
				continue
			}

			time.Sleep(interval + time.Duration(rand.Intn(int(interval))))

		}

	}()
	return nil
}

func (s *AsyncBatchKV) load() error {
	ctx, cancel := context.WithTimeout(context.Background(), time.Hour)
	defer cancel()

	tags, err := s.get(ctx)
	if err != nil {
		return fmt.Errorf("get tags: %w", err)
	}

	s.tags = tags
	return nil
}

func (s *AsyncBatchKV) get(ctx context.Context) (map[model.FrameUniqueID]*tag_core.ObjectProfile, error) {
	ids, err := s.ContentIDKV.Get(ctx, struct{}{})
	if err != nil {
		return nil, fmt.Errorf("get content ids: %w", err)
	}

	result := make(map[model.FrameUniqueID]*tag_core.ObjectProfile, len(ids))

	slice := slices.Paginate(ids, pageSize)
	for _, ids := range slice {
		tags, err := s.ContentTagBatchKV.Get(ctx, ids)
		if err != nil {
			log.Errorf(ctx, "AsyncBatchKV get tags failed: %v", err)
			continue
		}

		for id, tag := range tags {
			result[id] = tag
		}
	}

	log.Warnf(ctx, "AsyncBatchKV get tags success: %v, all content ids: %v", len(result), len(ids))
	if float64(len(result))/float64(len(ids)) < 0.8 {
		return nil, fmt.Errorf("AsyncBatchKV get tags success rate too low.")
	}
	return result, nil
}

func (s *AsyncBatchKV) Get(ctx context.Context, ids []model.FrameUniqueID) (map[model.FrameUniqueID]*tag_core.ObjectProfile, error) {
	if len(ids) == 0 {
		return map[model.FrameUniqueID]*tag_core.ObjectProfile{}, nil
	}

	resp := make(map[model.FrameUniqueID]*tag_core.ObjectProfile, len(ids))
	for _, id := range ids {
		tag, ok := s.tags[id]
		if !ok {
			continue
		}
		resp[id] = tag
	}

	return resp, nil
}

func (s *AsyncBatchKV) Set(ctx context.Context, kvs map[model.FrameUniqueID]*tag_core.ObjectProfile) error {
	return nil
}

func (s *AsyncBatchKV) Del(ctx context.Context, ids []model.FrameUniqueID) error {
	return nil
}
