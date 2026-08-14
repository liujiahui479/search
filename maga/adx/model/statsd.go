package model

const (
	RecallCountMetricsBucket            = "ad-assigner-tower.recall.request.%s.%d.count"
	RecallTimeoutMetricsBucket          = "ad-assigner-tower.recall.timeout.%s.%d.count"
	RecallDeliverMetricsBucket          = "ad-assigner-tower.recall.deliver.%s.%d.count"
	RecallDeliverByDealIDMetricsBucket  = "ad-assigner-tower.recall.deliver.%s.%d.%d.count"
	RecallTimingMetricsBucket           = "ad-assigner-tower.recall.timing.%s.%d"
	CheckTimingMetricsBucket            = "ad-assigner-tower.check.timing.%s.%d"
	DeliverMetricsBucket                = "ad-assigner-tower.deliver.%s.%d.count"
	CaidCheckMetricsBucket              = "ad-assigner-tower.caid.%s.%d.count"
	CaidRequestMetricsBucket            = "ad-assigner-tower.request_caid.%s"
	PushAdxCreativeAuditMetricsBucket   = "ad-assigner-tower.third.creative.machine_audit.hit.%d"
	PreviewCacheOverMetricsBucket       = "ad-assigner-tower.cache_preview.gen_cid.%d.%d.over_cnt"
	PreviewCacheNoCreativeMetricsBucket = "ad-assigner-tower.cache_preview.gen_cid.%d.%d.fail"
	RecallPDBMetricsBucket              = "ad-assigner-tower.recall_ad.%s.pdb.%d"
	RecallPDMetricsBucket               = "ad-assigner-tower.recall_ad.%s.pd.%d"
	RecallTanxMetricsBucket             = "ad-assigner-tower.recall_tanx.third.pid.%s"
	ThirdPreCheckMetricsBucket          = "ad-assigner-tower.third_pre_check.filter.reason.%s.deal.%d"
	ThirdReasonFilter                   = "ad-assigner-tower.adx.filter.zone.%d.%s.reason.%s"
	ThirdReasonOrderFilter              = "ad-assigner-tower.adx.filter.zone.%d.%s.%s.%d.reason.%s"
)

const (
	BucketZPlus        = "ZPlus"
	BucketPlutusBottom = "PlutusBottom"
	BucketPlutus       = "Plutus"
	BucketGloryBottom  = "GloryBottom"
	BucketGlory        = "Glory"
)
