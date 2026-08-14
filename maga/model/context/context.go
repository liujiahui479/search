package context

import (
	"strings"
	"time"
)

type Context struct {
	Pandora any

	Headers         map[string]string
	ContentMeta     *ContentMeta
	Preview         *Preview
	Search          *SearchInfo
	Timestamp       time.Time
	PVID            string
	ZoneID          int64
	PlatformType    int64
	ClientVersion   string
	UserAgent       string
	Referer         string
	UserBrushNum    int64
	Prefetch        bool
	UserIP          string
	Scroll          string
	Sugar           string
	AppZa           string
	Location        string
	AdSlotPositions []int64
	PVIDs           []string
	ChannelID       int64
	IsDebug         bool
	LiveArea        int64
	CityCode        int64
	IsBaggageFlow   bool
	StartType       StartType
	BundleID        string
	MediaSourceType string
	ThirdZoneID     string
	BundleVersion   string
	UserIPV4        string
	AppType         int

	Response any
}

const (
	APPTypeZhiHu  = 0
	APPTypeLite   = 1
	APPTypeYanYan = 2
)

const (
	Platform_Unknown      int64 = 0
	Platform_DesktopWeb   int64 = 1
	Platform_TabletWeb    int64 = 2
	Platform_MobileWeb    int64 = 3
	Platform_AndroidPhone int64 = 4
	Platform_AndroidPad   int64 = 5
	Platform_iPhone       int64 = 6
	Platform_iPad         int64 = 7
	Platform_WechatApp    int64 = 8
	Platform_BaiduApp     int64 = 9
	Platform_DesktopWin   int64 = 10
	Platform_DesktopMac   int64 = 11
)

func (c *Context) PlatformToString() string {
	switch c.PlatformType {
	case Platform_Unknown:
		return "Unknown"
	case Platform_DesktopWeb:
		return "DesktopWeb"
	case Platform_TabletWeb:
		return "TabletWeb"
	case Platform_MobileWeb:
		return "MobileWeb"
	case Platform_AndroidPhone:
		return "AndroidPhone"
	case Platform_AndroidPad:
		return "AndroidPad"
	case Platform_iPhone:
		return "iPhone"
	case Platform_iPad:
		return "iPad"
	case Platform_WechatApp:
		return "WechatApp"
	case Platform_BaiduApp:
		return "BaiduApp"
	case Platform_DesktopWin:
		return "DesktopWin"
	case Platform_DesktopMac:
		return "DesktopMac"
	}

	return ""
}

func (c *Context) GetCVString() string {
	return strings.ReplaceAll(c.Headers["x-app-version"], " ", "-")
}
