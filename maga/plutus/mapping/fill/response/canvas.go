package response

import (
	"context"
	"strconv"
	"strings"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/creativedb"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	"git.in.zhihu.com/ad-engine/tower/maga/util/version"

	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
)

const defaultCanvasSize = 8

const (
	creativeCanvasAndroidVersion = "5.41"
	creativeCanvasIosVersion     = "4.39"
)

func isCreativeCanvasZone(adZoneID int64) bool {
	creativeCanvasZone := map[int64]struct{}{
		modelZone.AdZoneAppFeed:               {},
		modelZone.AdZoneAppAnswerRecommend:    {},
		modelZone.AdZoneAppQuestionFeed:       {},
		modelZone.AdZoneAppCommentsCard:       {},
		modelZone.AdZoneAppAnswerNewBig:       {},
		modelZone.AdZoneArticleBottom:         {},
		modelZone.AdZoneShortContainerAnswer:  {},
		modelZone.AdZoneShortContainerArticle: {},
	}

	_, ok := creativeCanvasZone[adZoneID]
	return ok
}

const (
	formID                = "form_id"
	canvasContent         = "canvas_content"
	phoneNum              = "phone"
	creativeCanvasContent = "creative_content"
	creativeFormID        = "creative_form_id"
	submitURL             = "submit_url"
)

func (f *FillResponseLogic) constructCanvas(ctx context.Context, request *model.FrameRequestContext, user *model.FrameUser, item *model.FrameItem) map[string]string {
	canvasData := plutusModel.GetCreativeInfo(ctx, item).CanvasData
	if canvasData == nil {
		return nil
	}

	canvas := make(map[string]string, defaultCanvasSize)

	if canvasData.CanvasLanding != nil {
		f.addCanvasInfo(canvas, canvasData.CanvasLanding, creativedb.CanvasTypeLanding)
	}

	if canvasData.CanvasPopping != nil {
		if isCreativeCanvasZone(request.GetBizContext().ZoneID) &&
			version.Compare(request.GetBizContext().ClientVersion, f.getCreativeCanvasVersion(request.GetBizContext().PlatformType)) &&
			version.Compare(plutusContext.PlutusContext(request.GetBizContext().Pandora).CanvasVersion, canvasData.CanvasPopping.Version) {
			f.addCanvasInfo(canvas, canvasData.CanvasPopping, creativedb.CanvasTypePopping)
		}
	}

	if plutusModel.GetUserDMPPhoneNumber(ctx, user) != "" && len(canvas) > 0 {
		canvas[phoneNum] = plutusModel.GetUserDMPPhoneNumber(ctx, user)
	}
	return canvas
}

func (f *FillResponseLogic) getCreativeCanvasVersion(platform int64) string {
	switch platform {
	case modelContext.PlatformTypeAndroid:
		return creativeCanvasAndroidVersion
	case modelContext.PlatformTypeIOS:
		return creativeCanvasIosVersion
	default:
		return ""
	}
}

func (f *FillResponseLogic) addCanvasInfo(canvas map[string]string, info *creativedb.CanvasInfo, canvasType int64) {
	switch canvasType {
	case creativedb.CanvasTypeLanding:
		if info.FormToken != "" {
			f.addCanvas(canvas, formID, info.FormToken)
		} else {
			f.addCanvas(canvas, formID, strconv.FormatInt(info.ID, 10))
		}
		f.addCanvas(canvas, canvasContent, info.Content)
		f.addCanvas(canvas, submitURL, info.SubmitURL)
	case creativedb.CanvasTypePopping:
		if info.FormToken != "" {
			f.addCanvas(canvas, creativeFormID, info.FormToken)
		} else {
			f.addCanvas(canvas, creativeFormID, strconv.FormatInt(info.ID, 10))
		}
		f.addCanvas(canvas, creativeCanvasContent, info.Content)
		f.addCanvas(canvas, submitURL, info.SubmitURL)
	default:
		return
	}
}

func (f *FillResponseLogic) addCanvas(canvas map[string]string, key, value string) {
	if key != "" && value != "" {
		canvas[key] = value
	}
}

func (f *FillResponseLogic) isCanvasLandingURL(landing string) bool {
	canvasHost := []string{
		"https://world.zhihu.com",
		"https://www.zhihu.com/world",
	}

	for _, str := range canvasHost {
		if strings.HasPrefix(landing, str) {
			return true
		}
	}
	return false
}
