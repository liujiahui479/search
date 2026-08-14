package third

import (
	"context"

	uuid "github.com/satori/go.uuid"

	adxItem "git.in.zhihu.com/ad-engine/tower/maga/adx/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxdsp"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxorder"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxthirdadzone"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/template"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
)

type ThirdInfo struct {
	AdxDsp         *adxdsp.AdxDsp
	AdxOrder       *adxorder.AdxOrder
	AdxThirdAdZone *adxthirdadzone.AdxThirdAdZone
	ZhiHuTemplate  *template.ZhiHuTemplate
	PDBThird       *adxItem.PDBThird
	SessionID      string
}

type ThirdRecaller struct {
	Recaller  func(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, thirdInfo *ThirdInfo) []*model.FrameItem
	ThirdInfo *ThirdInfo
}

func NewThirdRecaller(
	recaller func(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, thirdInfo *ThirdInfo) []*model.FrameItem,
	adxDsp *adxdsp.AdxDsp,
	adxOrder *adxorder.AdxOrder,
	adxThirdAdZone *adxthirdadzone.AdxThirdAdZone,
	zhiHuTemplate *template.ZhiHuTemplate,
	pdbThird *adxItem.PDBThird,
) *ThirdRecaller {
	return &ThirdRecaller{
		Recaller: recaller,
		ThirdInfo: &ThirdInfo{
			AdxDsp:         adxDsp,
			AdxOrder:       adxOrder,
			AdxThirdAdZone: adxThirdAdZone,
			ZhiHuTemplate:  zhiHuTemplate,
			PDBThird:       pdbThird,
			SessionID:      uuid.NewV4().String(),
		},
	}
}
