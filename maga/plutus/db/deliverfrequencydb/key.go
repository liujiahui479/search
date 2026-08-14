package deliverfrequencydb

const maxTimeDefaultValue = 86400

type Key struct {
	DeliverFrequencyType int
	UID                  int64
}

type dbDeliverFrequency struct {
	DataType      int    `DB:"data_type"`
	UID           int64  `DB:"uid"`
	IntervalAsset string `DB:"interval_asset"`
}
