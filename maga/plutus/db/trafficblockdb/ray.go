package trafficblockdb

type TrafficBlock struct {
	AdvertiserID int64  `db:"advertiser_id"`
	Zone         string `db:"ad_zone_ids"`
	TemplateName string `db:"template_name"`
	Templates    []string
	AdZoneIDs    []int64
}
