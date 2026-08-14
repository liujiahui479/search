package frequency

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"git.in.zhihu.com/go/base/telemetry/log"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/deliverxfrequencydb"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	plutusUser "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/user"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/target"
)

// @TYPE: user
type FrequencyDeliverX struct {
	*target.Logger

	Rdb *deliverxfrequencydb.RedisDB `inject:"redis"`
}

func (fd *FrequencyDeliverX) InitLogic(name string, config map[string]string) (any, error) {
	fd.Logger = target.NewLogger(name, config)
	fd.LogFunc = fd.do
	return fd, nil
}

func (fd *FrequencyDeliverX) do(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {
	if zone.IsNuwaFamily(requestCtx.GetBizContext().ZoneID) {
		return nil
	}

	pandoraCtx := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora)
	id := fd.getID(user, requestCtx.GetBizContext().ZoneID)
	if id == "" {
		fd.setDefaultData(pandoraCtx)
		return nil
	}
	packageData, e := fd.getPackageProductUIDDeliverX(ctx, requestCtx, id)
	if e != nil {
		log.Errorf(ctx, "get package frequency deliverx data error:[%s] %s", id, e.Error())
		pandoraCtx.PackageProductUIDDeliverX = map[int64][]int64{}
	} else {
		pandoraCtx.PackageProductUIDDeliverX = packageData
	}

	keys := fd.getKeys(requestCtx, id)
	if len(keys) == 0 {
		fd.setDefaultData(pandoraCtx)
		return nil
	}
	data, e := fd.Rdb.Get(ctx, keys)
	if e != nil {
		log.Errorf(ctx, "get frequency deliverx data error:[%s] %s", id, e.Error())
		return nil
	}
	if len(data) != 2 {
		log.Errorf(ctx, "get frequency deliverx data return len: %d", len(data))
		return nil
	}
	pandoraCtx.ProductUIDDeliverX = data[0]
	pandoraCtx.CreativeIDDeliverX = data[1]

	return nil
}

func (fd *FrequencyDeliverX) getKeys(requestCtx *model.FrameRequestContext, id string) []string {
	pandoraCtx := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora)
	switch pandoraCtx.FrequencyType {
	case plutusContext.FrequencyTypeFeed:
		return []string{fmt.Sprintf("pf:%s", id), fmt.Sprintf("ca:%s", id)}
	case plutusContext.FrequencyType777:
		return []string{fmt.Sprintf("puu:%d:%d:%s", pandoraCtx.FrequencyType, requestCtx.GetBizContext().ZoneID, id), fmt.Sprintf("ci:%d:%s", pandoraCtx.FrequencyType, id)}
	case plutusContext.FrequencyType26Q2, plutusContext.FrequencyTypePC:
		return []string{fmt.Sprintf("p26q2:%s", id), fmt.Sprintf("ca:%s", id)}
	}
	return nil
}

func (fd *FrequencyDeliverX) getPackageProductUIDDeliverX(ctx context.Context, requestCtx *model.FrameRequestContext, uid string) (map[int64][]int64, error) {
	if requestCtx.GetBizContext().ZoneID != modelZone.AdZoneZhiMengFeed || requestCtx.GetBizContext().BundleID != "com.taobao.live" {
		return map[int64][]int64{}, nil
	}
	key := fmt.Sprintf("product:package:%s:%s", strings.ReplaceAll(requestCtx.GetBizContext().BundleID, ".", "_"), uid)
	data, e := fd.Rdb.GetZMFreq(ctx, key)
	if e != nil {
		return nil, e
	}
	if data == nil {
		return nil, nil
	}
	return data, nil
}

func (fd *FrequencyDeliverX) getID(user *model.FrameUser, zoneID int64) string {
	if user.MemberId() > 0 {
		return strconv.FormatInt(user.MemberId(), 10)
	}
	pandoraUser := plutusUser.PlutusUser(user.GetBizUser().Pandora)
	if zoneID == modelZone.AdZoneZhiMengFeed && pandoraUser.OneID > 0 {
		return strconv.FormatInt(pandoraUser.OneID, 10)
	}
	return pandoraUser.UserTrackID
}

func (fd *FrequencyDeliverX) setDefaultData(pandoraCtx *plutusContext.Context) {
	pandoraCtx.ProductUIDDeliverX = map[int64][]int64{}
	pandoraCtx.CreativeIDDeliverX = map[int64][]int64{}
	pandoraCtx.PackageProductUIDDeliverX = map[int64][]int64{}
}
