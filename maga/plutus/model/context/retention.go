package context

type RetentionData struct {
	Click       map[int64]int64
	Install1    []string
	Install3    []string
	Install7    []string
	Launch1     []string
	Launch3     []string
	Launch7     []string
	NextRetain  []string
	Cost        map[int64]float64
	NotOK       bool
	DeliverUUID []int64
}
