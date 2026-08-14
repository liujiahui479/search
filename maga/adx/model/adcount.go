package model

const (
	nextAdCount    = 151
	defaultAdCount = 1
)

func AdCount(adZoneID int64, adSlotPositions []int64) int {
	if IsNext(adZoneID) {
		return nextAdCount
	}
	if len(adSlotPositions) > 0 {
		return len(adSlotPositions)
	}
	return defaultAdCount
}
