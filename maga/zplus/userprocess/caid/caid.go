package caid

import (
	"context"
	"fmt"
	"strings"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelUser "git.in.zhihu.com/ad-engine/tower/maga/model/user"
	"git.in.zhihu.com/go/base/redis"
)

type CaidLogic struct {
	*model.FrameUserLogic

	Rdb redis.Client `inject:"caidRedis"`
}

func (r *CaidLogic) InitLogic(name string, config map[string]string) (any, error) {
	r.FrameUserLogic = model.NewFrameUserLogic(name, config)
	r.UserFunc = r.getCaid
	return r, nil
}

func NewCaidLogic(name string, config map[string]string, rdb redis.Client) *CaidLogic {
	res := &CaidLogic{
		FrameUserLogic: model.NewFrameUserLogic(name, config),
		Rdb:            rdb,
	}
	res.UserFunc = res.getCaid
	return res
}

func (r *CaidLogic) getCaid(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {
	var caid, caid2 string

	if user.GetBizUser().DeviceInfo.OS == "iPhone" {
		if deviceInfo := user.GetBizUser().DeviceInfo; deviceInfo != nil {
			caids := user.GetBizUser().DeviceInfo.CAIDs
			for key, value := range caids {
				if key == 0 {
					caid = value.Caid
				} else if key == 1 {
					caid2 = value.Caid
				}
			}
		}
	}
	if caid == "" {
		caid, caid2 = r.getCaidFromRedis(ctx, user.MemberId())
	}

	caids := make([]*modelUser.CaidInfo, 0, 2)
	caids = append(caids, &modelUser.CaidInfo{
		Caid: caid,
	}, &modelUser.CaidInfo{
		Caid: caid2,
	})

	user.GetBizUser().DeviceInfo.CAIDs = caids

	return nil
}

func (r *CaidLogic) getCaidFromRedis(ctx context.Context, memberID int64) (string, string) {
	var resByUser string
	var caid, caid2 string
	redisKeyByMember := "caid:user:%d"

	if memberID != 0 {
		resByUser, _ = r.Rdb.Get(ctx, fmt.Sprintf(redisKeyByMember, memberID)).Result()
	}

	if resByUser != "" {
		caids := strings.Split(resByUser, "|")
		for index, val := range caids {
			if index == 0 {
				caid = val
			} else if index == 1 {
				caid2 = val
			}
		}
	}
	return caid, caid2
}
