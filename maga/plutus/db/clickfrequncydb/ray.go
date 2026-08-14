package clickfrequncydb

const (
	ClickFrequencyDataType    = 1
	ClickFrequencyDataTypeLen = 2
)

type ClickFrequency struct {
	CreativeID int64 `db:"creative_id"`
	Interval   int64 `db:"interval_second"`
}
