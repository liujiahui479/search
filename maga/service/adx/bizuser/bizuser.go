package bizuser

import (
	"strconv"

	"git.in.zhihu.com/one-rpc-go/thrift-assigner_thrift/assigner_thrift"

	modelUser "git.in.zhihu.com/ad-engine/tower/maga/model/user"
)

func NewBizUser(request *assigner_thrift.Request, deviceInfo *modelUser.DeviceInfo) *modelUser.User {
	return &modelUser.User{
		DeviceInfo:          newModelUserDeviceInfo(request, deviceInfo),
		OneID:               oneID(request.GetInfo()),
		IsNewUser:           request.GetIsNewUser(),
		UserTrackID:         request.GetUserTrackID(),
		Gender:              gender(request),
		Age:                 request.GetAge(),
		InstalledAPPList:    request.GetAppList(),
		NewInstalledAPPList: request.GetAppListNew(),
	}
}

func oneID(info map[string]string) int64 {
	value, err := strconv.ParseInt(info["one_id"], 10, 64)
	if err != nil || value <= 0 {
		return 0
	}
	return value
}

func gender(request *assigner_thrift.Request) modelUser.Gender {
	if !request.IsSetGender() {
		return modelUser.GenderDefault
	}
	switch request.GetGender() {
	case assigner_thrift.Gender_FEMALE:
		return modelUser.GenderFemale
	case assigner_thrift.Gender_MALE:
		return modelUser.GenderMale
	default:
		return modelUser.GenderDefault
	}
}
func newModelUserDeviceInfo(request *assigner_thrift.Request, deviceInfo *modelUser.DeviceInfo) *modelUser.DeviceInfo {
	if deviceInfo == nil {
		deviceInfo = &modelUser.DeviceInfo{}
	}
	deviceInfo.Network = int64(request.GetNetwork())
	deviceInfo.Resolution = request.GetResolution()
	deviceInfo.DeviceType = request.Info["DEVICETYPE"]
	return deviceInfo
}
