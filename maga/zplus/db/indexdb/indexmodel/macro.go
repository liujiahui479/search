package indexmodel

import (
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	md "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/promotion"
)

const (
	MsgTypeDel int8 = 0
	MsgTypeUpd int8 = 1
)

type CPData struct {
	*md.CreativePromotion
	Version     int64
	IndexStatus int8
	CreativeID  int64
	ContentKey  string
	UniqueID    model.FrameUniqueID
}
