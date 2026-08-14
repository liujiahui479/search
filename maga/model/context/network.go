package context

const (
	NetworkTypeDefault int64 = 0
	NetworkTypeWIFI    int64 = 1
	NetworkType2G      int64 = 2
	NetworkType3G      int64 = 3
	NetworkType4G      int64 = 4
	NetworkType5G      int64 = 5
)

const (
	OperatorUnknown      = 0
	OperatorChinaMobile  = 1
	OperatorChinaUnicom  = 2
	OperatorChinaTelecom = 3
	OperatorChinaTieTong = 4
)

const (
	NetWorkWifiStr = "WIFI"
	NetWork2GStr   = "2G"
	NetWork3GStr   = "3G"
	NetWork4GStr   = "4G"
	NetWork5GStr   = "5G"
)

var carrierMap = map[string]int{
	"46000": OperatorChinaMobile,
	"46002": OperatorChinaMobile,
	"46007": OperatorChinaMobile,
	"46004": OperatorChinaMobile,
	"46008": OperatorChinaMobile,
	"46001": OperatorChinaUnicom,
	"46006": OperatorChinaUnicom,
	"46009": OperatorChinaUnicom,
	"46003": OperatorChinaTelecom,
	"46005": OperatorChinaTelecom,
	"46011": OperatorChinaMobile,
	"46020": OperatorChinaTieTong,
}

func GetOperator(code string) int {
	if val, ok := carrierMap[code]; ok {
		return val
	} else {
		return OperatorUnknown
	}
}

func GetNetworkStr(network int64) string {
	switch network {
	case NetworkTypeWIFI:
		return NetWorkWifiStr
	case NetworkType2G:
		return NetWork2GStr
	case NetworkType3G:
		return NetWork3GStr
	case NetworkType4G:
		return NetWork4GStr
	case NetworkType5G:
		return NetWork5GStr
	}
	return ""
}
