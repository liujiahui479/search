package adxthirdadzone

type AdxThirdAdZone struct {
	ThZoneID   string     `db:"third_zid"`
	ZoneID     int64      `db:"zone_id"`
	ZoneIDs    string     `db:"zone_ids"`
	DSPID      int64      `db:"dsp_id"`
	PlatformID int64      `db:"platform_id"`
	Info       *Info      `db:"info"`
	Extension  *Extension `db:"extension"`
	Status     int64      `db:"status"`
}
