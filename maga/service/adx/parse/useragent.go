package parse

import (
	"strings"

	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
)

func PlatformFromUserAgent(ua string) (int64, string) {
	if ua == "" {
		return modelContext.PlatformTypeDefault, modelContext.PlatformUnsetStr
	}
	if strings.Contains(ua, "iPhone") {
		return modelContext.PlatformTypeIOS, modelContext.PlatformIOSStr
	}
	if strings.Contains(ua, "Android") {
		return modelContext.PlatformTypeAndroid, modelContext.PlatformAndroidStr
	}
	if strings.Contains(ua, "Windows NT") {
		return modelContext.PlatformTypeWindows, modelContext.PlatformWindowsStr
	}
	if strings.Contains(ua, "Macintosh") {
		return modelContext.PlatformTypeMacosx, modelContext.PlatformMacOSXStr
	}
	if strings.Contains(ua, "HarmonyOS") || strings.Contains(ua, "OpenHarmony") {
		return modelContext.PlatformHarmonyApp, modelContext.PlatformHarmonyAppStr
	}
	return modelContext.PlatformTypeDefault, modelContext.PlatformUnsetStr
}

func ClientVersionFromUserAgent(ua string) string {
	if !strings.Contains(ua, "ZhihuHybrid") {
		return ""
	}
	tag := "osee2unifiedReleaseVersion"
	if parts := strings.Split(ua, tag); len(parts) > 1 {
		var version string
		i := strings.Index(parts[1], " ")
		version = parts[1][1:i]
		return version
	}
	return ""
}
