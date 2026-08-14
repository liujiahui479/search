package promotion

const (
	IntelligentTimeStatusDisable int8 = iota
	IntelligentTimeStatusEnable
)

type Targeting struct {
	Area                  map[string][]int64 `json:"area"`
	LiveArea              map[string][]int64 `json:"locationArea"`
	AllArea               map[string][]int64 `json:"allArea"`
	Gender                []int64            `json:"gender"`
	Age                   []int64            `json:"age"`
	OS                    []int64            `json:"os"`
	Interest              []int64            `json:"interest"`
	Time                  map[int64][]int64  `json:"time"`
	OrientationCrowd      []string           `json:"orientationCrowd"`
	ExcludeCrowd          []string           `json:"excludeCrowd"`
	IntelligentTimeStatus int8               `json:"intelligentTimeStatus"`

	ZoneIDs             []int64
	ServingLevel        []ServingLevel
	AreaMap             map[string]struct{}
	LiveAreaMap         map[string]struct{}
	GenderMap           map[int64]struct{}
	AgeMap              map[int64]struct{}
	OSMap               map[int64]struct{}
	InterestMap         map[string]struct{}
	TimeMap             map[int64]struct{}
	OrientationCrowdMap map[string]struct{}
	ExcludeCrowdMap     map[string]struct{}
}

type ZoneBidFactor struct {
	ZoneID int64 `json:"zoneId"`
	Factor int64 `json:"factor"`
	Valid  int64 `json:"valid"`
}

type ServingLevel struct {
	Date  string
	Level int8
}

func (t *Targeting) SetZoneIDs(zoneIDs map[int64]struct{}) {
	for k := range zoneIDs {
		t.ZoneIDs = append(t.ZoneIDs, k)
	}
}

func (t *Targeting) SetServingLevel(servingLevels map[string]int) {
	for k, v := range servingLevels {
		if int8(v) == XgFgQuit {
			continue
		}
		t.ServingLevel = append(t.ServingLevel, ServingLevel{
			Date:  k,
			Level: int8(v),
		})
	}
}

func (t *Targeting) SetArea(area map[string]struct{}) {
	t.AreaMap = area
}

func (t *Targeting) SetLiveArea(liveArea map[string]struct{}) {
	t.LiveAreaMap = liveArea
}

func (t *Targeting) IsEnableIntelligentTimeFilter() bool {
	return t.IntelligentTimeStatus == IntelligentTimeStatusEnable
}
