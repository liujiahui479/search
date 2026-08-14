package imagestyle

import (
	"context"
	"fmt"
	"math/rand"

	"git.in.zhihu.com/go/base/telemetry/statsd"
	"github.com/chenyanchen/db"
	"golang.org/x/exp/slices"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/imagestyledb"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/mapping"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/model/promotion"
)

type ImagestyleLogic struct {
	*mapping.Paginator
	OcpcStyleKV   db.KV[int64, imagestyledb.MixStyle] `inject:"OcpcImageStyleKV"`
	StyleKV       db.KV[int64, imagestyledb.MixStyle] `inject:"imageStyleKV"`
	RandomPercent int                                 `inject:"randomPercent"`
	BlackList     []int64                             `inject:"blackList"`
	WhiteList     []int64                             `inject:"whiteList"`
}

func NewImagestyleLogic(name string, config map[string]string, randomPercent int, blackList, whiteList []int64, skv, oskv db.KV[int64, imagestyledb.MixStyle]) *ImagestyleLogic {
	res := &ImagestyleLogic{
		Paginator:     mapping.NewPaginator(name, config),
		OcpcStyleKV:   oskv,
		StyleKV:       skv,
		RandomPercent: randomPercent,
		BlackList:     blackList,
		WhiteList:     whiteList,
	}
	res.Func = res.getImageStyle
	return res
}

func (r *ImagestyleLogic) InitLogic(name string, config map[string]string) (any, error) {
	r.Paginator = mapping.NewPaginator(name, config)
	r.Func = r.getImageStyle
	return r, nil
}

func (r *ImagestyleLogic) getImageStyle(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {

	for _, item := range items {
		bizItem := zplusItem.ZplusItem3(item)

		if slices.Contains(r.BlackList, item.GetBizItem().CreativeID) {
			statsd.Increment(fmt.Sprintf(statsdBestStyleCreativeCnt, item.GetBizItem().CreativeID, 0))
			continue
		}

		base := 100
		if rand.Intn(base) < r.RandomPercent {
			bizItem.GetBusiness().ImageStyle = r.randStyle()
			continue
		}

		if bizItem.Promotion.CostType == promotion.CostTypeOCPX {
			style, _ := r.OcpcStyleKV.Get(ctx, item.GetBizItem().CreativeID)
			bizItem.GetBusiness().ImageStyle = int64(style.Style)
		} else {
			style, _ := r.StyleKV.Get(ctx, item.GetBizItem().CreativeID)
			bizItem.GetBusiness().ImageStyle = int64(style.Style)
		}

		if slices.Contains(r.WhiteList, item.GetBizItem().CreativeID) {
			statsd.Increment(fmt.Sprintf(statsdBestStyleCreativeCnt, item.GetBizItem().CreativeID, bizItem.GetBusiness().ImageStyle))
		}

		statsd.Increment(fmt.Sprintf(statsdBestStyleCnt, "v2", bizItem.GetBusiness().ImageStyle))
	}

	return items, nil
}

func (r *ImagestyleLogic) randStyle() int64 {

	styleList := []int64{1, 4}

	randStyle := styleList[rand.Intn(len(styleList))]

	statsd.Increment(fmt.Sprintf(statsdBestStyleCnt, "random", randStyle))
	return randStyle
}

const (
	statsdBestStyleCnt         = "zplus_engine.best_style.%v.image_style.%v.count"
	statsdBestStyleCreativeCnt = "zplus_engine.best_style_list.creative_id.%v.image_style.%v.count"
	statsdBestStyleAderidCnt   = "zplus_engine.best_style_list.aderid.%v.image_style.%v.count"
)
