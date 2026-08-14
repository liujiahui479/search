package deliverx_creative

import "git.in.zhihu.com/pb-go/zai-proto/ai/content"

type Key struct {
	ZoneID   int
	MemberID int64
}

type Value struct {
	CreativeID  int64
	ContentType content.DocType_Type
	ContentID   int64
	ActionTime  int64
}
