package native

import (
	"context"
	"strconv"
	"strings"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/util/apollo"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/mapping"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"

	"git.in.zhihu.com/go/base/telemetry/log"
)

type NativeLogic struct {
	*mapping.Paginator

	conf *map[int64]struct{}
}

func NewNativeLogic(name string, config map[string]string) *NativeLogic {
	nativeLogic := &NativeLogic{
		Paginator: mapping.NewPaginator(name, config),
	}
	if err := apollo.Monitoring("application", "native_creative_white_list", nativeLogic.parseNativeCreativeWhiteConf, &nativeLogic.conf); err != nil {
		log.Fatal(context.Background(), "monitoring native_creative_white_list: ", err)
	}
	nativeLogic.Func = nativeLogic.SetIsNative
	return nativeLogic
}

func (n *NativeLogic) InitLogic(name string, config map[string]string) (any, error) {
	n.Paginator = mapping.NewPaginator(name, config)
	n.Func = n.SetIsNative

	if err := apollo.Monitoring("application", "native_creative_white_list", n.parseNativeCreativeWhiteConf, &n.conf); err != nil {
		log.Fatal(context.Background(), "monitoring native_creative_white_list: ", err)
	}

	return n, nil
}

func (n *NativeLogic) SetIsNative(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	for _, item := range items {
		bizItem := zplusItem.ZplusItem3(item)
		if _, ok := (*n.conf)[item.GetBizItem().CreativeID]; ok {
			bizItem.GetBusiness().IsNative = true
		}
	}
	return items, nil
}

func (n *NativeLogic) parseNativeCreativeWhiteConf(value string) (map[int64]struct{}, error) {
	list := strings.Split(value, ",")
	res := make(map[int64]struct{}, len(list))
	for _, idStr := range list {
		if idStr == "" {
			continue
		}
		id, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			return nil, err
		}
		res[id] = struct{}{}
	}
	return res, nil
}
