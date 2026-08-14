package deliverx

import (
	"context"
	"fmt"

	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/deliverxdb"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
)

type DeliverXFetcher struct {
	*model.FrameUserLogic

	DeliverXKV db.KV[deliverxdb.Key, []string] `inject:"DeliverXKV"`
}

func NewDeliverXFetcher(
	name string,
	config map[string]string,
	deliverXKV db.KV[deliverxdb.Key, []string],
) *DeliverXFetcher {
	fetcher := &DeliverXFetcher{
		FrameUserLogic: model.NewFrameUserLogic(name, config),
		DeliverXKV:     deliverXKV,
	}
	fetcher.UserFunc = fetcher.fetch
	return fetcher
}

func (f *DeliverXFetcher) InitLogic(name string, config map[string]string) (any, error) {
	f.FrameUserLogic = model.NewFrameUserLogic(name, config)
	f.UserFunc = f.fetch
	return f, nil
}

func (f *DeliverXFetcher) fetch(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {
	bizContext := zplusContext.ZplusContext2(requestCtx.GetBizContext().Pandora)

	deliverX, err := f.DeliverXKV.Get(ctx, deliverxdb.Key{
		ZaRequestID: requestCtx.GetBizContext().Headers[zplusContext.HeaderXZaRequestID],
		MemberID:    user.MemberId(),
	})
	if err != nil {
		return fmt.Errorf("get deliverx: %w", err)
	}

	if bizContext.Internal == nil {
		bizContext.Internal = &zplusContext.InternalData{}
	}

	bizContext.Internal.DeliverX = deliverX
	return nil
}
