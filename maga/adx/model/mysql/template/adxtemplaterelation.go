package template

type AdxTemplateRelation struct {
	ID            int64  `json:"id"`
	AdxTemplateID int64  `json:"adx_template_id"`
	AdZoneID      int64  `json:"ad_zone_id"`
	System        int64  `json:"system"`
	Location      string `json:"location"`
	TemplateName  string `json:"template_name"`
	Status        int64  `json:"status"`
}
