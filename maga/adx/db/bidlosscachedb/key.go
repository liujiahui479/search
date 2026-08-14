package bidlosscachedb

import (
	"crypto/md5"
	"fmt"

	"git.in.zhihu.com/one-rpc-go/grpc-dream-albert/albert"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
)

const redisKeyPrefix = "adx:blc"

type CacheKey struct {
	ZoneGroupID int64
	DeviceID    string
	MemberID    int64
	IP          string
}

func (k CacheKey) IsValid() bool {
	return k.ZoneGroupID > 0 && k.DeviceID != "" && k.MemberID != 0 && k.IP != ""
}

func (k CacheKey) String() string {
	ipMD5 := fmt.Sprintf("%x", md5.Sum([]byte(k.IP)))[:16]
	return fmt.Sprintf("%s:%d:%s:%d:%s",
		redisKeyPrefix, k.ZoneGroupID, k.DeviceID, k.MemberID, ipMD5)
}

type CachedItem struct {
	Bid      *albert.Bid `json:"bid"`
	BidPrice int64       `json:"bid_price"`
	DspID    int64       `json:"dsp_id"`
	OrderID  int64       `json:"order_id"`
	ZoneID   int64       `json:"zone_id"`
}

func buildCacheKey(zoneGroups *[][]int64, reqCtx *model.FrameRequestContext, user *model.FrameUser) CacheKey {
	bizCtx := reqCtx.GetBizContext()
	device := user.GetBizUser().DeviceInfo
	var deviceID string
	switch bizCtx.PlatformType {
	case modelContext.PlatformTypeAndroid:
		deviceID = device.OAID
	case modelContext.PlatformTypeIOS:
		deviceID = device.IDFA
	}
	return CacheKey{
		ZoneGroupID: ZoneGroupID(zoneGroups, bizCtx.ZoneID),
		DeviceID:    deviceID,
		MemberID:    user.MemberId(),
		IP:          bizCtx.UserIP,
	}
}

func ZoneGroupID(zoneGroups *[][]int64, zoneID int64) int64 {
	if zoneGroups == nil {
		return 0
	}
	for i, group := range *zoneGroups {
		for _, id := range group {
			if id == zoneID {
				return int64(i + 1)
			}
		}
	}
	return 0
}
