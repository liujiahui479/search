package deliverctcvrdb

type Five311Result struct {
	Per20 float64 `redis:"per_20"`
	Per30 float64 `redis:"per_30"`
	Per40 float64 `redis:"per_40"`
}
