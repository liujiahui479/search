package zhihuadzone

const (
	StrategyPlutusOnly int64 = 0
)
const appPlatform = 1

type ZhiHuAdZone struct {
	ZoneID     int64  `db:"id"`
	Name       string `db:"name"`
	Platform   int64  `db:"platform"`
	Width      int64  `db:"width"`
	Height     int64  `db:"height"`
	BreqPlutus bool   `db:"breq_plutus"`
	Strategy   int64  `db:"strategy"`
	Info       *Info  `db:"info"`
	Status     int64  `db:"status"`
}

func (z *ZhiHuAdZone) IsAPP() bool {
	if z == nil {
		return false
	}
	return z.Platform == appPlatform
}
