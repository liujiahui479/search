package userfeature

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
	zplusUser "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/user"
)

type BuildUserThemeScoreMapLogic struct{}

func (l *BuildUserThemeScoreMapLogic) ProcessMapping(_ context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, _ []*model.FrameItem) error {
	zplusContext.ZplusContext3(requestCtx).SetUserThemeScores(l.buildUserThemeScoreMap(user))
	return nil
}

func (l *BuildUserThemeScoreMapLogic) buildUserThemeScoreMap(user *model.FrameUser) map[int64]float64 {
	res := make(map[int64]float64)
	if user == nil {
		return res
	}
	bizUser := zplusUser.ZplusUser3(user)
	if bizUser == nil || bizUser.Features == nil || bizUser.Features.UserInfo == nil {
		return res
	}
	for _, meta := range bizUser.Features.UserInfo.GetTagCoreInfo().GetTextThemeShortTerm().GetMetas() {
		if meta.GetId() == 0 {
			continue
		}
		if score, ok := res[meta.GetId()]; !ok || meta.GetScore() > score {
			res[meta.GetId()] = meta.GetScore()
		}
	}
	for _, meta := range bizUser.Features.UserInfo.GetTagCoreInfo().GetTextThemeLongTerm().GetMetas() {
		if meta.GetId() == 0 {
			continue
		}
		if score, ok := res[meta.GetId()]; !ok || meta.GetScore() > score {
			res[meta.GetId()] = meta.GetScore()
		}
	}
	return res
}
