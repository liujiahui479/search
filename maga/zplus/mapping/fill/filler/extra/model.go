package extra

import (
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelItem "git.in.zhihu.com/ad-engine/tower/maga/model/item"
	model2 "git.in.zhihu.com/ad-engine/tower/maga/zplus/mapping/fill/filler/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/mapping/fill/filler/track"
)

type BuilderParam struct {
	RequestCtx      *model.FrameRequestContext
	User            *model.FrameUser
	Item            *modelItem.Item
	BaseTrack       *track.BaseTrackParam
	BootAdvertisrKV db.KV[string, *model2.BootAdvertisersConfig]
	SessionID       string
	Index           int
}

type ExtraApollKey struct {
	CommonEdApollofKey   string
	ZoneEdApolloKey      string
	CommonTrackApolloKey string
	ZoneTrackApolloKey   string
}
