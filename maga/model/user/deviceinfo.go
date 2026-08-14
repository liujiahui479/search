package user

type GeoInfo struct {
	Latitude  float64
	Longitude float64
	Timestamp int64
}

type DeviceInfo struct {
	CAIDs          []*CaidInfo
	Geo            *GeoInfo
	DeviceType     string
	OS             string
	Network        int64
	IMEI           string
	Model          string
	IMEIMd5        string
	OAID           string
	OAIDMd5        string
	AndroidID      string
	AndroidIDMd5   string
	AAID           string
	IDFA           string
	IDFV           string
	LNG            string
	LAT            string
	LNGLAT         string
	LNGLATTime     string
	IdfaSrc        string
	IDFAMd5        string
	MAC            string
	MACMd5         string
	Brand          string
	UDID           string
	OsVersion      string
	DeviceNameMd5  string
	BootTime       string
	BootMark       string
	UpdateMark     string
	CountryCode    string
	Language       string
	Machine        string
	Carrier        string
	CarrierCode    string
	Memory         string
	Disk           string
	SysFileTime    string
	HardwareModel  string
	TimeZone       string
	VerCodeOfHMS   string
	VerCodeOfAG    string
	ScreenWidth    string
	ScreenHeight   string
	Resolution     string
	OAIDMSA        string
	VersionCode    string
	VersionName    string
	PlatformOS     int64
	Installer      string
	OperatorType   string
	Product        string
	OAIDH          string
	Release        string
	DeviceInitTime string
}

const (
	OsUnset   = 0
	OsIOS     = 1
	OsAndroid = 2
	OsMacOS   = 3
	OsWindows = 4
	OsWPhone  = 5
)

func (d *DeviceInfo) IsPcRequest() bool {
	return d.PlatformOS == OsMacOS || d.PlatformOS == OsWindows
}
