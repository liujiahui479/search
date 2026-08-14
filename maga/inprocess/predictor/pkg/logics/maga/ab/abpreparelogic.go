package ab

import (
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/db/abdb"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
)

type AbPrepareLogic struct {
	*model.FrameABInitLogic

	AbKV db.KV[abdb.Key, map[string]string] `inject:"abKV"`
}

func NewAbPrepareLogic(name string, config map[string]string, abKV db.KV[abdb.Key, map[string]string]) *AbPrepareLogic {
	l := &AbPrepareLogic{
		FrameABInitLogic: model.NewFrameABInitLogic(name, config),
		AbKV:             abKV,
	}
	l.SetAbMapGetter(l)
	return l
}

func (r *AbPrepareLogic) InitLogic(name string, config map[string]string) (any, error) {
	r.FrameABInitLogic = model.NewFrameABInitLogic(name, config)
	r.SetAbMapGetter(r)
	return r, nil
}

func (r *AbPrepareLogic) ReadAb(requestCtx *model.FrameRequestContext, user *model.FrameUser) map[string]string {

	clientID := user.ClientId()
	memberID := user.MemberId()

	abKey := abdb.Key{
		ClientID: clientID,
		MemberID: uint64(memberID),
	}
	abHitValMap, _ := r.AbKV.Get(requestCtx.GetCommonContext().SysContext(), abKey)

	return abHitValMap
}
