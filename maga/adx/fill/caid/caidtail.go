package caid

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_thrift/assigner_thrift/caid"
)

// @TYPE: user
type CAIDTail struct {
	*model.FrameUserLogic
}

func (r *CAIDTail) InitLogic(name string, config map[string]string) (any, error) {
	r.FrameUserLogic = model.NewFrameUserLogic(name, config)
	r.UserFunc = r.tailCAID
	r.SetNeedSignal(true)
	return r, nil
}

func (r *CAIDTail) tailCAID(_ context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {
	requestCtx.GetBizContext().Response = &caid.CAIDResponse{
		Caids: r.constructCAID(user),
	}
	return nil
}

func (r *CAIDTail) constructCAID(user *model.FrameUser) []*caid.CAID {
	if user.GetBizUser().DeviceInfo == nil || len(user.GetBizUser().DeviceInfo.CAIDs) == 0 {
		return nil
	}
	caids := make([]*caid.CAID, 0, len(user.GetBizUser().DeviceInfo.CAIDs))
	for _, c := range user.GetBizUser().DeviceInfo.CAIDs {
		if c == nil {
			continue
		}
		caids = append(caids, &caid.CAID{
			Caid:    c.Caid,
			Version: c.Version,
		})
	}
	return caids
}
