package ab

import (
	"github.com/chenyanchen/db"
	"github.com/duke-git/lancet/v2/maputil"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/abdb"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
)

type AbLogic struct {
	*model.FrameABInitLogic
	ABKV      db.KV[abdb.Key, map[string]string]            `inject:"abKV"`
	HyperAbKV db.KV[abdb.Key, map[string]*abdb.HyperExpVal] `inject:"hyperAbKV"`
}

func NewAbLogic(
	name string,
	config map[string]string,
	abKV db.KV[abdb.Key, map[string]string],
	hyperAbKV db.KV[abdb.Key, map[string]*abdb.HyperExpVal],
) *AbLogic {
	l := &AbLogic{
		FrameABInitLogic: model.NewFrameABInitLogic(name, config),
		ABKV:             abKV,
		HyperAbKV:        hyperAbKV,
	}
	l.SetAbMapGetter(l)
	return l
}

func (r *AbLogic) InitLogic(name string, config map[string]string) (any, error) {
	r.FrameABInitLogic = model.NewFrameABInitLogic(name, config)
	r.SetAbMapGetter(r)
	return r, nil
}

func (r *AbLogic) ReadAb(requestCtx *model.FrameRequestContext, user *model.FrameUser) map[string]string {

	abKey := abdb.Key{
		ClientID: user.ClientId(),
		MemberID: uint64(user.MemberId()),
	}
	abHitValMap, _ := r.ABKV.Get(requestCtx.GetCommonContext().SysContext(), abKey)
	hyperHitValMap, _ := r.HyperAbKV.Get(requestCtx.GetCommonContext().SysContext(), abKey)
	hyperHitGroup, hyperHitDetail := r.parseHyperExpVal(hyperHitValMap)

	zplusContext.ZplusContext2(requestCtx.GetBizContext().Pandora).HyperExpHitDetail = hyperHitDetail
	return maputil.Merge(abHitValMap, hyperHitGroup)
}

func (r *AbLogic) parseHyperExpVal(hyperHitValMap map[string]*abdb.HyperExpVal) (map[string]string, map[string]string) {
	hitGroupMap := make(map[string]string, len(hyperHitValMap))
	hitDetail := make(map[string]string, len(hyperHitValMap))
	for k, v := range hyperHitValMap {
		if v != nil {
			hitGroupMap[k] = v.ExpVal
			hitDetail[k] = v.ValDetail
		}
	}

	return hitGroupMap, hitDetail
}
