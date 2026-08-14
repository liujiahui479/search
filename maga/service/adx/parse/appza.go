package parse

import (
	"strings"

	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelUser "git.in.zhihu.com/ad-engine/tower/maga/model/user"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_thrift/assigner_thrift"
)

func AppZa(request *assigner_thrift.Request, deviceInfo *modelUser.DeviceInfo) (map[string]string, int64) {
	za := request.GetAppZa()
	if za == "" {
		return nil, 0
	}
	var platform int64
	headers := map[string]string{}
	appZaSlice := strings.Split(*request.AppZa, "&")
	for _, za := range appZaSlice {
		zaSlice := strings.Split(za, "=")
		if len(zaSlice) != 2 {
			continue
		}
		tmpk := strings.ToUpper(strings.TrimSpace(zaSlice[0]))
		tmpv := strings.TrimSpace(zaSlice[1])
		switch tmpk {
		case "RELEASE":
			deviceInfo.OsVersion = tmpv
		case "MAC":
			deviceInfo.MAC = tmpk
		case "OS":
			platform = paserPlatform(tmpv)
			deviceInfo.OS = tmpv
		case "BRAND":
			deviceInfo.Brand = tmpv
		case "MODEL":
			deviceInfo.Model = tmpv
		case "HEIGHT":
			deviceInfo.ScreenHeight = tmpv
		case "WIDTH":
			deviceInfo.ScreenWidth = tmpv
		case "OPERATORTYPE":
			deviceInfo.CarrierCode = tmpv
		case "VERSIONCODE":
			deviceInfo.VersionCode = tmpv
		}
		headers[tmpk] = tmpv
	}
	return headers, platform
}

func paserPlatform(platform string) int64 {
	if platform == "" {
		return modelContext.PlatformTypeDefault
	}
	switch platform {
	case modelContext.PlatformAndroidStr:
		return modelContext.PlatformTypeAndroid
	case modelContext.PlatformIOSStr:
		return modelContext.PlatformTypeIOS
	case modelContext.PlatformMacOSXStr:
		return modelContext.PlatformTypeMacosx
	case modelContext.PlatformWindowsStr:
		return modelContext.PlatformTypeWindows
	case modelContext.PlatformHarmonyAppStr:
		return modelContext.PlatformHarmonyApp

	}
	return modelContext.PlatformTypeDefault
}
