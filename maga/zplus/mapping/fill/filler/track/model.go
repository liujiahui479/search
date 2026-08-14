package track

import (
	"strings"

	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	magaItem "git.in.zhihu.com/ad-engine/tower/maga/model/item"
	magaUser "git.in.zhihu.com/ad-engine/tower/maga/model/user"
	model2 "git.in.zhihu.com/ad-engine/tower/maga/zplus/mapping/fill/filler/model"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	zplusUser "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/user"
)

type GenerateParam struct {
	RequestCtx               *model.FrameRequestContext
	User                     *model.FrameUser
	Item                     *zplusItem.Item
	MagaItem                 *magaItem.Item
	BaseTrack                *BaseTrackParam
	BootAdvertisrKV          db.KV[string, *model2.BootAdvertisersConfig]
	URLQueryInfo             *model2.TrackURLQueryInfo
	SessionID                string
	Index                    int
	OTrack, ITrack, BidTrack string
	CallbacScheme            string
	EDEncrypted              string
}

type BaseTrackParam struct {
	IDFA        string
	AAID        string
	IMEI        string
	OAID        string
	AndroidID   string
	IDFV        string
	Platform    int64
	UserIP      string
	UserIPV4    string
	UserAgent   string
	NetworkType string
	MAC         string
	UDID        string
	Lng         string
	Lat         string
	LngLat      string
	LngLatTime  string
	RequestID   string
	IsDuIDFA    bool
	CAID        string
	CAID2       string

	UserEquipmentInfo *zplusUser.UserEquipment
}

func GenerateBaseTrackParam(
	requestCtx *model.FrameRequestContext,
	user *model.FrameUser,
) *BaseTrackParam {
	bizCtx := zplusContext.ZplusContext3(requestCtx)
	bt := &BaseTrackParam{}
	bizUser := user.GetBizUser()
	if bizUser.DeviceInfo != nil {
		var isDuIDFA bool
		if bizUser.DeviceInfo.IdfaSrc == zplusContext.HeaderDuIDFA {
			isDuIDFA = true
		}
		bt.IDFA = bizUser.DeviceInfo.IDFA
		bt.AAID = bizUser.DeviceInfo.AAID
		bt.IMEI = bizUser.DeviceInfo.IMEI
		bt.OAID = bizUser.DeviceInfo.OAID
		bt.AndroidID = bizUser.DeviceInfo.AndroidID
		bt.IDFV = bizUser.DeviceInfo.IDFV
		bt.MAC = bizUser.DeviceInfo.MAC
		bt.UDID = bizUser.DeviceInfo.UDID
		bt.Lng = bizUser.DeviceInfo.LNG
		bt.Lat = bizUser.DeviceInfo.LAT
		bt.LngLat = bizUser.DeviceInfo.LNGLAT
		bt.LngLatTime = bizUser.DeviceInfo.LNGLATTime
		bt.IsDuIDFA = isDuIDFA
	}
	bt.RequestID = bizCtx.RequestID
	if xNetWorkType, ok := requestCtx.GetBizContext().Headers[zplusContext.HeaderXNetWorkType]; ok {
		bt.NetworkType = strings.ToLower(xNetWorkType)
	}

	bt.UserIP = requestCtx.GetBizContext().UserIP
	bt.UserIPV4 = requestCtx.GetBizContext().UserIPV4

	if ua, ok := requestCtx.GetBizContext().Headers[zplusContext.HeaderUserAgent]; ok {
		bt.UserAgent = ua
		bt.Platform = user.GetBizUser().DeviceInfo.PlatformOS
	}

	if bt.Platform == zplusUser.OsIOS {
		caid1, caid2 := magaUser.CaidsString(bizUser.DeviceInfo.CAIDs)
		bt.CAID = caid1
		bt.CAID2 = caid2
	}

	zpUser := zplusUser.ZplusUser3(user)
	bt.UserEquipmentInfo = zpUser.UserEquipmentInfo
	return bt
}
