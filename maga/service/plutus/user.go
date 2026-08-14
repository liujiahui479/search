package service

import (
	"context"
	"strconv"
	"strings"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_engine_thrift/assigner_engine_thrift"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelUser "git.in.zhihu.com/ad-engine/tower/maga/model/user"
	"git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	plutusUser "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/user"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/util/crypto"
	"git.in.zhihu.com/go/base/telemetry/statsd"
)

func (s *PlutusService) constructUser(ctx context.Context, request *assigner_engine_thrift.Request, header map[string]string, user *model.FrameUser) {
	pandoraUser := &plutusUser.User{
		UserTrackID: request.GetUserTrackID(),
		VIPType:     int64(request.GetVipType()),
	}
	bizUser := &modelUser.User{
		Pandora:             pandoraUser,
		InstalledAPPList:    request.AppList,
		Gender:              modelUser.Gender(request.GetGender()),
		Age:                 modelUser.AgeUnkonwn,
		NewInstalledAPPList: request.GetAppListNew(),
	}
	if len(header["real_app_list"]) > 0 {
		bizUser.RealInstalledAPPList = strings.Split(header["real_app_list"], ",")
	}
	user.SetBizUser(bizUser)
	user.SetMemberHashId(request.GetMemberHashID())
	user.SetClientId(header["udid"])

	if request.GetUserID() != "" {
		if userID, err := strconv.ParseInt(request.GetUserID(), 10, 64); err != nil {
			log.Errorf(ctx, "request userID: %s is not int64", request.GetUserID())
		} else {
			user.SetMemberId(userID)
		}
	}
	if oneID := s.getOneID(header); oneID != nil {
		pandoraUser.OneID = *oneID
	}
	if request.GetAdZoneID() == zone.AdZoneZhiMengFeed {
		if _, ok := header["udid"]; ok {
			statsd.Increment("ad-assigner.request_client_id.10005.udid.count")
		}
		if pandoraUser.OneID > 0 {
			user.SetClientId(strconv.FormatInt(pandoraUser.OneID, 10))
		}
	}

	bizUser.DeviceInfo = &modelUser.DeviceInfo{
		CAIDs:        s.getCAID(header),
		Network:      int64(request.GetNetwork()),
		ScreenWidth:  header["width"],
		ScreenHeight: header["height"],
		IMEI:         header["imei"],
		AndroidID:    header["android_id"],
		IDFA:         header["idfa"],
		IDFAMd5:      header["idfa_md5"],
		OAIDMd5:      header["oaid_md5"],
		OAID:         header["oaid"],
		MAC:          header["mac"],
		OsVersion:    header["release"],
		Brand:        header["brand"],
		Model:        header["model"],
	}
	if pandoraUser.UserTrackID == "" && user.MemberId() == 0 && modelZone.IsMIconZone(request.GetAdZoneID()) && header["device_source"] == "oneid" {
		pandoraUser.UserTrackID = s.genUserTrackID(bizUser.DeviceInfo)
	}
}

func (s *PlutusService) genUserTrackID(deviceModel *modelUser.DeviceInfo) string {
	if deviceModel.IDFA != "" {
		return crypto.MD5([]byte(deviceModel.IDFA))
	} else if deviceModel.OAID != "" {
		return crypto.MD5([]byte(deviceModel.OAID))
	} else if deviceModel.IDFAMd5 != "" {
		return deviceModel.IDFAMd5
	} else if deviceModel.OAIDMd5 != "" {
		return deviceModel.OAIDMd5
	}
	return ""
}

func (s *PlutusService) getOneID(info map[string]string) *int64 {
	v, ok := info["one_id"]
	if !ok || v == "" {
		return nil
	}
	if id, err := strconv.ParseInt(v, 10, 64); err == nil {
		return &id
	}
	return nil
}
