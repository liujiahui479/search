package trackdata

import (
	"context"
	"fmt"
	"time"

	"git.in.zhihu.com/go/base/redis"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/trackdatadb"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/util/json"
)

type TrackDataLogic struct {
	Client redis.Client `inject:"deliver_log"`
	writer *trackdatadb.TrackDataWriter
}

func (l *TrackDataLogic) Load(ctx context.Context, name string, config map[string]string) error {
	l.writer = &trackdatadb.TrackDataWriter{Client: l.Client}
	return nil
}

func (l *TrackDataLogic) ProcessMapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	if l.writer == nil || len(items) == 0 {
		return nil
	}

	expMap := requestCtx.GetCommonContext().AbMap()
	userFields := l.buildUserFields(expMap)
	targets := l.collectTargets(ctx, items)

	writeCtx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	_ = l.writer.WriteBatch(writeCtx, targets, userFields, l.buildCreativeFields)
	return nil
}

func (l *TrackDataLogic) buildCreativeFields(item *plutusItem.Item) []trackdatadb.TrackDataField {
	return []trackdatadb.TrackDataField{
		{Name: "rank_dcvr", Value: func() string { return fmt.Sprintf("%v", item.RankDCVR) }},
		{Name: "model_dcvr", Value: func() string { return fmt.Sprintf("%v", item.ModelDCVR) }},
	}
}

func (l *TrackDataLogic) buildUserFields(expIDs map[string]string) []trackdatadb.TrackDataField {
	return []trackdatadb.TrackDataField{
		{Name: "expids", Value: func() string { b, _ := json.Marshal(expIDs); return string(b) }},
	}
}

func (l *TrackDataLogic) collectTargets(ctx context.Context, items []*model.FrameItem) []trackdatadb.TrackDataTarget {
	targets := make([]trackdatadb.TrackDataTarget, 0, len(items)*2)
	for _, item := range items {
		p := plutusItem.PlutusItem(item.GetBizItem().Pandora)
		targets = append(targets, trackdatadb.TrackDataTarget{
			SessionID: plutusModel.GetDeliverID(ctx, item),
			Item:      p,
		})
		if p != nil {
			for _, child := range p.CarouselItems {
				targets = append(targets, trackdatadb.TrackDataTarget{
					SessionID: plutusModel.GetDeliverID(ctx, child),
					Item:      plutusItem.PlutusItem(child.GetBizItem().Pandora),
				})
			}
		}
	}
	return targets
}
