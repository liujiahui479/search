package ximarta

const XimaRtaTK = "0b4d87b5cb8e26f6"

const apolloKeyXimaRtaConfig = "xima_rta_config"

const (
	rtaBidWeightBucket = "plutus-adserver-service.rta.token.%s.user.%d.weight.%d.count"
)

type XimaRtaConfig struct {
	Channel   string `json:"channel"`
	SecretKey string `json:"secret_key"`

	AdvertiserRtaIDs map[string][]string `json:"advertiser_rta_ids"`
}
