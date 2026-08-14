package newuser

import (
	"context"
	"fmt"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/one-rpc-go/thrift-member_thrift/member_thrift/member"
)

type NewUser struct {
	MemberService member.MemberService `inject:"member_service"`
}

const (
	newUser = "ad_assigner.new_0.%v.count"
)

func (n NewUser) ProcessUser(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {
	if user.MemberId() == 0 {
		return nil
	}
	userInfo, err := n.MemberService.CheckIsNewUser(ctx, user.MemberId())
	if err != nil {
		log.Errorf(ctx, "CheckIsNewUser service err: %v", err)
		return nil
	}
	if userInfo != nil {
		user.GetBizUser().New0User = userInfo.IsNewUser
		statsd.Increment(fmt.Sprintf(newUser, userInfo.IsNewUser))
	}
	return nil
}
