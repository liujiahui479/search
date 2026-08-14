package contentleveldb

import (
	"context"
	"fmt"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/one-rpc-go/grpc-tag-core/tag_core"
	"github.com/chenyanchen/db"
)

type FromContentTagKV struct {
	ContentTagBatchKV db.BatchKV[model.FrameUniqueID, *tag_core.ObjectProfile] `inject:"contentTagBatchKV"`
}

func (s *FromContentTagKV) InitKV(config map[string]string) (any, error) {
	return s, nil
}

func NewFromContentTag(contentTagBatchKV db.BatchKV[model.FrameUniqueID, *tag_core.ObjectProfile]) *FromContentTagKV {
	return &FromContentTagKV{ContentTagBatchKV: contentTagBatchKV}
}

const tagCoreContentLevel = "content_subjective_level"

func (s *FromContentTagKV) Get(ctx context.Context, ids []model.FrameUniqueID) (map[model.FrameUniqueID]string, error) {
	profiles, err := s.ContentTagBatchKV.Get(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("get content tag: %w", err)
	}

	result := make(map[model.FrameUniqueID]string, len(profiles))
	for id, profile := range profiles {

		tagsMap := profile.GetTags()
		if tagsMap == nil {
			continue
		}
		tags, ok := tagsMap[tagCoreContentLevel]
		if !ok {
			continue
		}
		items := tags.GetTagItems()
		if len(items) == 0 {
			continue
		}
		infos := items[0].GetTagValueInfos()
		if len(infos) == 0 {
			continue
		}

		result[id] = infos[0].GetTagValue()
	}

	return result, nil
}

func (s *FromContentTagKV) Set(ctx context.Context, kvs map[model.FrameUniqueID]string) error {
	return nil
}

func (s *FromContentTagKV) Del(ctx context.Context, ids []model.FrameUniqueID) error {
	return nil
}
