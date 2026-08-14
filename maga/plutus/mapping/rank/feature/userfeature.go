package feature

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/effectuserdb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/packagelabeldb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/mapping/rank/feature/userfeaturehandler"
	plutusUser "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/user"
	featureProto "git.in.zhihu.com/pb-go/feature-schema-proto/feature"
	"github.com/chenyanchen/db"
)

type UserFeatureLogic struct {
	PackageLabelKV        *packagelabeldb.PackageLabelKV                     `inject:"packageLabelKV"`
	PackageRatioMappingKV *packagelabeldb.PackageRatioMappingKV              `inject:"packageRatioMappingKV"`
	UserEffectRollingKV   db.KV[int64, *effectuserdb.UserEffectRollingStats] `inject:"leagueUserEffectRollingKV"`
	UserFeatureKV         db.KV[int64, *featureProto.UserInfo]               `inject:"leagueUserFeatureRPCKV"`
	NewContext            int                                                `option:"new_context"`

	handler *userfeaturehandler.UserFeatureHandler
}

func (f *UserFeatureLogic) Load(ctx context.Context, name string, config map[string]string) error {
	f.handler = userfeaturehandler.NewUserFeatureHandler(f.PackageLabelKV, f.PackageRatioMappingKV, f.UserEffectRollingKV, f.UserFeatureKV)
	return nil
}

func (f *UserFeatureLogic) ProcessMapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	pandoraUser := plutusUser.PlutusUser(user.GetBizUser().Pandora)
	if len(items) == 0 {
		return nil
	}
	if f.NewContext == 1 {
		ctx = context.Background()
	}
	if pandoraUser.Feature == nil {
		pandoraUser.Feature = f.handler.GenerateUserFeature(ctx, requestCtx, user)
	}
	return nil
}
