package context

import "strings"

const (
	PlatformTypeDefault int64 = 0
	PlatformTypeIOS     int64 = 1
	PlatformTypeAndroid int64 = 2
	PlatformTypeMacosx  int64 = 3
	PlatformTypeWindows int64 = 4
	PlatformHarmonyApp  int64 = 5
)

const (
	PlatformAndroidStr    string = "Android"
	PlatformIOSStr        string = "iOS"
	PlatformMacOSXStr     string = "Mac OS X"
	PlatformWindowsStr    string = "Windows"
	PlatformHarmonyAppStr string = "HarmonyOS"
	PlatformUnsetStr      string = "UnKnow"
)

func GetPlatformStr(platform int64) string {
	switch platform {
	case PlatformTypeIOS:
		return PlatformIOSStr
	case PlatformTypeAndroid:
		return PlatformAndroidStr
	case PlatformTypeMacosx:
		return PlatformMacOSXStr
	case PlatformTypeWindows:
		return PlatformWindowsStr
	case PlatformHarmonyApp:
		return PlatformHarmonyAppStr
	default:
		return PlatformUnsetStr
	}
}

func PlatformFromUserAgent(ua string) (int64, string) {
	if ua == "" {
		return PlatformTypeDefault, PlatformUnsetStr
	}
	if strings.Contains(ua, "iPhone") {
		return PlatformTypeIOS, PlatformIOSStr
	}
	if strings.Contains(ua, "Android") {
		return PlatformTypeAndroid, PlatformAndroidStr
	}
	if strings.Contains(ua, "Windows NT") {
		return PlatformTypeWindows, PlatformWindowsStr
	}
	if strings.Contains(ua, "Macintosh") {
		return PlatformTypeMacosx, PlatformMacOSXStr
	}
	if strings.Contains(ua, "HarmonyOS") || strings.Contains(ua, "OpenHarmony") {
		return PlatformHarmonyApp, PlatformHarmonyAppStr
	}
	return PlatformTypeDefault, PlatformUnsetStr
}
