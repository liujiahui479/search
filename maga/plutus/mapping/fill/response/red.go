package response

import (
	"context"
	"regexp"
	"strings"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"

	"git.in.zhihu.com/go/base/telemetry/log"
)

func (f *FillResponseLogic) isNeedRed(ctx context.Context, requestCtx *model.FrameRequestContext) bool {
	if requestCtx.GetBizContext().ZoneID == modelZone.AdZoneAppSearchPage &&
		len(plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).SearchWords) != 0 {
		return true
	}
	return false
}

func (f *FillResponseLogic) doRed(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	src string,
) string {
	if len(plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).SearchWords) == 0 {
		return src
	}

	reg, e := regexp.Compile("(?i:" + strings.Join(plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).SearchWords, "|") + ")")
	if e != nil {
		log.Errorf(ctx, "get red compile, err: %v", e)
		return src
	}

	return string(reg.ReplaceAllFunc([]byte(src), f.replaceEM))
}

func (f *FillResponseLogic) replaceEM(src []byte) []byte {
	return []byte("<em>" + string(src) + "</em>")
}
