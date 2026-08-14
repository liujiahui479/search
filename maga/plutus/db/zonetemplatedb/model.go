package zonetemplatedb

type zoneTemplate struct {
	ZoneID     int64 `db:"zone_id"`
	TemplateID int64 `db:"template_id"`
}
