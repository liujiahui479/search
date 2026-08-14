package clickfrequncydb

type Key struct {
	DataType   int64
	CreativeID int64
}

type Val struct {
	Lens           int
	ClickFrequency *ClickFrequency
}
