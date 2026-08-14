package model

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
)

const (
	TagFeature = "tag_feature"
	Feature    = "feature"

	MemberID = "member_id"
	ClientID = "client_id"

	CreativeID = "creative_id"
	AdID       = "ad_id"
	Ecpm       = "ecpm"

	ZoneID = "zone_id"
)

func GetClientID(ctx context.Context, userCtx *model.FrameUser) string {
	return userCtx.ClientId()
}

func GetMemberID(ctx context.Context, userCtx *model.FrameUser) int64 {
	return userCtx.MemberId()
}

func GetMemberHashID(ctx context.Context, userCtx *model.FrameUser) string {
	return userCtx.MemberHashId()
}
