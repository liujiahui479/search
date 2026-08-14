package dmpprod

import (
	"context"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/target"
	dprpc "git.in.zhihu.com/ad-engine/tower/maga/rpc/dmpprod"
)

const dmpProdTimeout = 30 * time.Millisecond

type DmpProdLogic struct {
	*target.Logger

	DmpProdService *dprpc.RPCClient `inject:"dmpProd"`
}

func (p *DmpProdLogic) InitLogic(name string, config map[string]string) (any, error) {
	p.Logger = target.NewLogger(name, config)
	p.LogFunc = p.get
	return p, nil
}

func (p *DmpProdLogic) get(
	ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser,
) error {
	userID := plutusModel.GetMemberID(ctx, user)
	if userID <= 0 {
		return nil
	}

	if crowdIds, _ := p.DmpProdService.GetDmpCrowdsWithTimeout(ctx, userID, dmpProdTimeout); len(crowdIds) > 0 {
		plutusModel.SetUserDMPCrowdIDs(ctx, user, typeconv.SliceToMap(crowdIds))
	}
	return nil
}
