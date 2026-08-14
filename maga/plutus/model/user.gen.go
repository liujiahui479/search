package model

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	plutusUser "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/user"

	"git.in.zhihu.com/one-rpc-go/grpc-tag-core/tag_core"
)

func GetIsBlockTraffic(ctx context.Context, userCtx *model.FrameUser) bool {
	return plutusUser.PlutusUser(userCtx.GetBizUser().Pandora).IsBlockTraffic
}

func SetIsBlockTraffic(ctx context.Context, userCtx *model.FrameUser, value bool) {
	plutusUser.PlutusUser(userCtx.GetBizUser().Pandora).IsBlockTraffic = value
}

func GetOneID(ctx context.Context, userCtx *model.FrameUser) int64 {
	return plutusUser.PlutusUser(userCtx.GetBizUser().Pandora).OneID
}

func SetOneID(ctx context.Context, userCtx *model.FrameUser, value int64) {
	plutusUser.PlutusUser(userCtx.GetBizUser().Pandora).OneID = value
}

func GetUserType(ctx context.Context, userCtx *model.FrameUser) int {
	return plutusUser.PlutusUser(userCtx.GetBizUser().Pandora).UserType
}

func SetUserType(ctx context.Context, userCtx *model.FrameUser, value int) {
	plutusUser.PlutusUser(userCtx.GetBizUser().Pandora).UserType = value
}

func GetVIPType(ctx context.Context, userCtx *model.FrameUser) int64 {
	return plutusUser.PlutusUser(userCtx.GetBizUser().Pandora).VIPType
}

func SetVIPType(ctx context.Context, userCtx *model.FrameUser, value int64) {
	plutusUser.PlutusUser(userCtx.GetBizUser().Pandora).VIPType = value
}

func GetUserTrackID(ctx context.Context, userCtx *model.FrameUser) string {
	return plutusUser.PlutusUser(userCtx.GetBizUser().Pandora).UserTrackID
}

func SetUserTrackID(ctx context.Context, userCtx *model.FrameUser, value string) {
	plutusUser.PlutusUser(userCtx.GetBizUser().Pandora).UserTrackID = value
}

func GetUserTagCoreInterest(ctx context.Context, userCtx *model.FrameUser) []*tag_core.TagValueInfo {
	return plutusUser.PlutusUser(userCtx.GetBizUser().Pandora).UserTagCoreInterest
}

func SetUserTagCoreInterest(ctx context.Context, userCtx *model.FrameUser, value []*tag_core.TagValueInfo) {
	plutusUser.PlutusUser(userCtx.GetBizUser().Pandora).UserTagCoreInterest = value
}

func GetUserDMPPhoneNumber(ctx context.Context, userCtx *model.FrameUser) string {
	return plutusUser.PlutusUser(userCtx.GetBizUser().Pandora).UserDMPPhoneNumber
}

func SetUserDMPPhoneNumber(ctx context.Context, userCtx *model.FrameUser, value string) {
	plutusUser.PlutusUser(userCtx.GetBizUser().Pandora).UserDMPPhoneNumber = value
}

func GetUserDMPTopic(ctx context.Context, userCtx *model.FrameUser) map[string]float64 {
	return plutusUser.PlutusUser(userCtx.GetBizUser().Pandora).UserDMPTopic
}

func SetUserDMPTopic(ctx context.Context, userCtx *model.FrameUser, value map[string]float64) {
	plutusUser.PlutusUser(userCtx.GetBizUser().Pandora).UserDMPTopic = value
}

func GetUserDMPAppPkgs(ctx context.Context, userCtx *model.FrameUser) []string {
	return plutusUser.PlutusUser(userCtx.GetBizUser().Pandora).UserDMPAppPkgs
}

func SetUserDMPAppPkgs(ctx context.Context, userCtx *model.FrameUser, value []string) {
	plutusUser.PlutusUser(userCtx.GetBizUser().Pandora).UserDMPAppPkgs = value
}

func GetUserDMPAppCategories(ctx context.Context, userCtx *model.FrameUser) []int64 {
	return plutusUser.PlutusUser(userCtx.GetBizUser().Pandora).UserDMPAppCategories
}

func SetUserDMPAppCategories(ctx context.Context, userCtx *model.FrameUser, value []int64) {
	plutusUser.PlutusUser(userCtx.GetBizUser().Pandora).UserDMPAppCategories = value
}

func GetUserDMPCrowdIDs(ctx context.Context, userCtx *model.FrameUser) map[string]struct{} {
	return plutusUser.PlutusUser(userCtx.GetBizUser().Pandora).UserDMPCrowdIDs
}

func SetUserDMPCrowdIDs(ctx context.Context, userCtx *model.FrameUser, value map[string]struct{}) {
	plutusUser.PlutusUser(userCtx.GetBizUser().Pandora).UserDMPCrowdIDs = value
}

func GetUserDMPRegisteredTime(ctx context.Context, userCtx *model.FrameUser) int64 {
	return plutusUser.PlutusUser(userCtx.GetBizUser().Pandora).UserDMPRegisteredTime
}

func SetUserDMPRegisteredTime(ctx context.Context, userCtx *model.FrameUser, value int64) {
	plutusUser.PlutusUser(userCtx.GetBizUser().Pandora).UserDMPRegisteredTime = value
}

func GetUserDMPAdZoneStrategy(ctx context.Context, userCtx *model.FrameUser) int64 {
	return plutusUser.PlutusUser(userCtx.GetBizUser().Pandora).UserDMPAdZoneStrategy
}

func SetUserDMPAdZoneStrategy(ctx context.Context, userCtx *model.FrameUser, value int64) {
	plutusUser.PlutusUser(userCtx.GetBizUser().Pandora).UserDMPAdZoneStrategy = value
}

func GetEquipmentPrice(ctx context.Context, userCtx *model.FrameUser) int64 {
	return plutusUser.PlutusUser(userCtx.GetBizUser().Pandora).EquipmentPrice
}

func SetEquipmentPrice(ctx context.Context, userCtx *model.FrameUser, value int64) {
	plutusUser.PlutusUser(userCtx.GetBizUser().Pandora).EquipmentPrice = value
}
