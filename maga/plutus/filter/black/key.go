package black

type BlackRequestParam struct {
	ZoneID        int64
	DeviceID      string
	CityCode      int64
	BrushNum      int64
	TimestampUnix int64

	UserType int
	MemberID int64

	AdvertiserBlack   []int64
	ProductIDBlack    map[int64]struct{}
	ProductUIDBlack   map[int64]struct{}
	IndustryBlack     map[int64]struct{}
	SupportTargetType map[string]struct{}

	FilterExp string
}
