package equipmentinfo

import (
	"context"
	"encoding/json"
	"fmt"

	"git.in.zhihu.com/go/base/redis"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	zplusUser "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/user"
)

type EquipmentInfoLogic struct {
	*model.FrameUserLogic

	Rdb redis.Client `inject:"redis"`
}

func (e *EquipmentInfoLogic) InitLogic(name string, config map[string]string) (any, error) {
	e.FrameUserLogic = model.NewFrameUserLogic(name, config)
	e.UserFunc = e.getEquipmentInfo
	return e, nil
}

func (e *EquipmentInfoLogic) getEquipmentInfo(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {
	if !user.GetBizUser().DeviceInfo.IsPcRequest() {
		return nil
	}

	res, err := e.Rdb.Get(ctx, fmt.Sprintf("ad-effect:member:%d", user.MemberId())).Result()

	if err != nil {
		return err
	}

	if res == "" {
		return nil
	}

	var equipmentInfo *zplusUser.UserEquipment
	err = json.Unmarshal([]byte(res), &equipmentInfo)
	if err != nil {
		return err
	}
	zplusUser.ZplusUser3(user).UserEquipmentInfo = equipmentInfo
	return nil
}
