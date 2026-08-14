package xgconfig

type NewInstallRetargetConfig struct {
	ProductUUID int64  `json:"productUuid"`
	DeepLink    string `json:"deeplink"`
}
