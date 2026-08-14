package featuresetdb

import "git.in.zhihu.com/ad-engine/tower/maga/model"

type Key struct {
	RequestID string
	ContentID model.FrameUniqueID
}
