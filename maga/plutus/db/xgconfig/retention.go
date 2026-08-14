package xgconfig

type DRetentionConfig struct {
	ProductUUID                int64  `json:"productUuid"`
	N                          int64  `json:"dRetention"`
	DeepLink                   string `json:"deeplink"`
	TargetNextDayRetentionRate int64  `json:"targetNextDayRetentionRate"`
	DeliveryPurpose            int64  `json:"deliveryPurpose"`
	CostBearer                 int64  `json:"costBearer"`
	FollowUpCostRatio          int64  `json:"followUpCostRatio"`
}

const (
	DeliveryPurposeInstall = 1
	DeliveryPurposeLaunch  = 2

	CostBearerPlatform = 1
	CostBearerCustomer = 2
)
