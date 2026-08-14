package rtadb

type blockConfig struct {
	ZoneID                  []int64 `json:"zoneIds"`
	Time                    []int64 `json:"time"`
	Frequency               int64   `json:"frequence"` //nolint:misspell
	InvalidRequestAvailable int     `json:"invalidRequestAvailable"`
}

type RTAInfo struct {
	Token                   string `db:"token"`
	QPSRate                 int    `db:"qps_rate"`
	BidURL                  string `db:"bid_url"`
	AdvertiserIDs           string `db:"advertiser_ids"`
	BlockRule               string `db:"blockrule"`
	RequestFields           string `db:"request_fields"`
	BlockZone               map[int64]struct{}
	BlockTime               map[int64]struct{}
	Frequency               int64
	Fields                  []string
	InvalidRequestAvailable int
}
