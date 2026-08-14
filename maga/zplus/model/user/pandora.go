package user

import "git.in.zhihu.com/ad-engine/tower/maga/model"

func ZplusUser2(pandora any) *User {
	return pandora.(*User)
}

func ZplusUser3(user *model.FrameUser) *User {
	return ZplusUser2(user.GetBizUser().Pandora)
}
