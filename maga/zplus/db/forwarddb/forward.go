package forwarddb

import (
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/genericdb/forwarddb"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/model/promotion"
	"github.com/chenyanchen/db"
	"github.com/go-redis/redis/v8"
)

type PromotionForward struct {
	source     db.KV[string, *promotion.Promotion]
	Rdb        redis.Cmdable `inject:"redis"`
	ProcessKey string        `inject:"processingKey"`
	GFName     string        `inject:"GfName"`
}

func (f *PromotionForward) InitKV(config map[string]string) (any, error) {
	f.source = forwarddb.NewForwardKV[*promotion.Promotion](f.Rdb, forwarddb.NewMapCast(), PromotionFields, f.ProcessKey, f.GFName)
	return f.source, nil
}

//nolint:gochecknoglobals
var PromotionFields = []string{
	"pt", "advertiser_id", "agent_id", "campaign_id", "ad_id", "product_id",

	"start_time", "end_time", "plan_pv", "serving_level", "serving_levels", "zoca_serving_level", "zoca_serving_levels", "cost_type",

	"status", "source", "bid_price", "search_bid_price", "targeting",

	"target", "zone_bid_factor", "zone_ids", "industry_id", "user_industry_id", "budget", "ocpx_status",

	"conversion_price", "ocpx_goal", "traffic_source", "media_type", "search_cost_type", "search_conversion_price",

	"search_ocpx_goal", "search_ocpx_status", "boot_id", "boot_info_state", "ecpc_status", "search_universal_advertising",

	"position_ids", "template_name", "content_target", "search_mask_keywords",
}
