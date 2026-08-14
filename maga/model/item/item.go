package item

type Item struct {
	AdID       int64   `gen:"true"`
	CreativeID int64   `gen:"true"`
	UserID     int64   `gen:"true"`
	CampaignID int64   `gen:"true"`
	BidType    int64   `gen:"true"`
	OcpcStatus int64   `gen:"true"`
	BidPrice   float64 `gen:"true"`
	Pandora    any
}
