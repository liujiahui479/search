package effectcreativedb

const batchHMGetPageSize = 100

const redisKeyFmt = "ad-effect:creative:%s"

var creativeRollingRedisFields = []string{

	"view_1d", "view_3d", "view_7d", "view_30d",
	"click_1d", "click_3d", "click_7d", "click_30d",
	"install_1d", "install_3d", "install_7d", "install_30d",
	"payment_1d", "payment_3d", "payment_7d", "payment_30d",
	"cost_1d", "cost_3d", "cost_7d", "cost_30d",
	"payment_amt_1d", "payment_amt_3d", "payment_amt_7d", "payment_amt_30d",

	"view_1h", "view_3h",
	"click_1h", "click_3h",
	"install_1h", "install_3h",
	"payment_1h", "payment_3h",
	"cost_1h", "cost_3h",
	"payment_amt_1h", "payment_amt_3h",
}

type CreativeRollingStats struct {
	View1D, View3D, View7D, View30D                         int64
	Click1D, Click3D, Click7D, Click30D                     int64
	Install1D, Install3D, Install7D, Install30D             int64
	Payment1D, Payment3D, Payment7D, Payment30D             int64
	Cost1D, Cost3D, Cost7D, Cost30D                         float64
	PaymentAmt1D, PaymentAmt3D, PaymentAmt7D, PaymentAmt30D float64

	View1H, View3H             int64
	Click1H, Click3H           int64
	Install1H, Install3H       int64
	Payment1H, Payment3H       int64
	Cost1H, Cost3H             float64
	PaymentAmt1H, PaymentAmt3H float64
}
