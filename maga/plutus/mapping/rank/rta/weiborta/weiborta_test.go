package weiborta

import (
	"context"
	"fmt"
	"net/http"
	"testing"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelUser "git.in.zhihu.com/ad-engine/tower/maga/model/user"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/rtadb"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/util/httpclient"
)

func TestWeiboRta_Do_AllBidEmptyAccountIDs(t *testing.T) {
	client := httpclient.NewClient(http.DefaultClient, time.Second)
	rta := NewWeiboRta(client)

	reqCtx := model.NewFrameRequestContext()
	reqCtx.SetBizContext(&modelContext.Context{
		Pandora: &plutusContext.Context{
			DeviceID:     "846818a862fb00f51994e8e062a9dec6",
			DeviceIDType: plutusModel.DeviceIDTypeIMEI,
		},
		PVID:         "pvid-123",
		PlatformType: modelContext.PlatformTypeAndroid,
	})

	user := model.NewFrameUserData()
	user.SetBizUser(&modelUser.User{DeviceInfo: &modelUser.DeviceInfo{}})

	tokenItem := &plutusContext.TokenItem{
		Info: &rtadb.RTAInfo{
			BidURL: "https://rtadata.sina.cn/zhihu_rta",
			Token:  WeiboRtaTK,
		},
		UserCampaigns: map[int64]map[int64]*plutusContext.BidStrategy{
			1001: {2001: {}},
			1002: {2002: {}},
		},
	}

	result, err := rta.Do(context.Background(), reqCtx, user, tokenItem)
	fmt.Println("result:", result)
	fmt.Println("err:", err)
}
