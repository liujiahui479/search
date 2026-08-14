package titleselector

import (
	"math/rand"
)

type MaxScoreDT struct {
	repeatedCount  int
	maxScore       float64
	hasOriginTitle bool
	result         interface{}
}

func NewMaxScoreDT() *MaxScoreDT {
	return &MaxScoreDT{}
}

func (msdt *MaxScoreDT) SetHasOriginTitle(hasOriginTitle bool) {
	msdt.hasOriginTitle = hasOriginTitle
}

func (msdt *MaxScoreDT) GetHasOriginTitle() bool {
	return msdt.hasOriginTitle
}

func (msdt *MaxScoreDT) GetRepeatedCount() int {
	return msdt.repeatedCount
}

func (msdt *MaxScoreDT) GetMaxScore() float64 {
	return msdt.maxScore
}

func (msdt *MaxScoreDT) GetResult() interface{} {
	return msdt.result
}

func (msdt *MaxScoreDT) IsGt(beComparedScore float64) bool {
	return msdt.maxScore > beComparedScore
}

func (msdt *MaxScoreDT) IsLt(beComparedScore float64) bool {
	return msdt.maxScore < beComparedScore
}

//nolint:gocritic
func (msdt *MaxScoreDT) CompareGT(curScore float64, dt interface{}) {

	if msdt.result == nil {
		msdt.repeatedCount = 1
		msdt.maxScore = curScore
		msdt.hasOriginTitle = false
		msdt.result = dt
		return
	}

	if msdt.IsGt(curScore) {

	} else if msdt.IsLt(curScore) {
		msdt.repeatedCount = 1
		msdt.maxScore = curScore
		msdt.hasOriginTitle = false
		msdt.result = dt
	} else {
		msdt.repeatedCount++
		if rand.Intn(msdt.repeatedCount) == 0 {
			msdt.result = dt
		}
	}
}
