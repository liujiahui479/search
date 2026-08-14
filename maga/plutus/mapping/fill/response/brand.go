package response

import "strings"

const localMarketPrefix = "market://details?id="

type marketPackageAndPrefix struct {
	packageName string
	storePrefix string
}

//nolint:gochecknoglobals
var brandMarket = map[string]*marketPackageAndPrefix{
	"huawei": {
		packageName: "com.huawei.appmarket",
		storePrefix: localMarketPrefix,
	},
	"honor": {
		packageName: "com.huawei.appmarket",
		storePrefix: localMarketPrefix,
	},
	"xiaomi": {
		packageName: "com.xiaomi.market",
		storePrefix: localMarketPrefix,
	},
	"oppo": {
		packageName: "com.heytap.market",
		storePrefix: localMarketPrefix,
	},
	"vivo": {
		packageName: "com.bbk.appstore",
		storePrefix: localMarketPrefix,
	},
	"redmi": {
		packageName: "com.xiaomi.market",
		storePrefix: localMarketPrefix,
	},
	"samsung": {
		packageName: "com.sec.android.app.samsungapps",
		storePrefix: "samsungapps://ProductDetail/",
	},
}

func GetMarketPacketAndPrefixByBrand(brand string) (string, string) {
	data, ok := brandMarket[strings.ToLower(brand)]
	if !ok || data == nil {
		return "", ""
	}
	return data.packageName, data.storePrefix
}

func IsMiBrand(brand string) bool {
	brand = strings.ToLower(brand)
	return brand == "xiaomi" || brand == "redmi"
}
