package forwarddb

import (
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/genericdb/forwarddb"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/model/promotion"
	"github.com/chenyanchen/db"
	"github.com/go-redis/redis/v8"
)

type CreativeForward struct {
	source     db.KV[string, *promotion.Creative]
	Rdb        redis.Cmdable `inject:"redis"`
	ProcessKey string        `inject:"processingKey"`
	GFName     string        `inject:"GfName"`
}

func (f *CreativeForward) InitKV(config map[string]string) (any, error) {
	f.source = forwarddb.NewForwardKV[*promotion.Creative](f.Rdb, forwarddb.NewMapCast(), CreativeFields, f.ProcessKey, f.GFName)
	return f.source, nil
}

//nolint:gochecknoglobals
var CreativeFields = []string{
	"ct", "pt", "creative_id", "uid", "content_group_id", "content", "content_id", "content_type", "imps", "view", "pv",

	"imptrackers", "clicktrackers", "activity_info", "content_plugin_relation", "validtrackers", "zm_status", "sim_hash_id", "question_id", "content_attach_uid", "cluster_id", "title", "landing_url", "parent_id", "boot_state",

	"tagore_second_levels", "content_plugin_domain_relation", "open_search_dynamic_title", "search_dynamic_titles", "open_dynamic_title", "dynamic_titles", "is_video_answer", "plugin_has_callback",

	"is_buy_search_keyword", "check_budget", "is_goods", "placement", "author_member_id", "search_word_recall", "content_ai_title", "creative_ai_title", "search_card_tag", "ai_title_switch",
}
