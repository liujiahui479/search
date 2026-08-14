package adv2

import (
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"
	"git.in.zhihu.com/ad-engine/turbo/track"
)

type TrackReplace struct {
	requestCtx *model.FrameRequestContext
	user       *model.FrameUser
	param      *track.TrackParam
}

func newTrackReplace(requestCtx *model.FrameRequestContext, user *model.FrameUser) *TrackReplace {
	trackParam := &track.TrackParam{}
	switch requestCtx.GetBizContext().PlatformType {
	case modelContext.PlatformTypeAndroid:
		trackParam.Platform = track.PlatformAndroid
	case modelContext.PlatformTypeIOS:
		trackParam.Platform = track.PlatformIOS
	}
	device := user.GetBizUser().DeviceInfo
	if len(device.CAIDs) > 0 {
		if device.CAIDs[0].Caid != "" && device.CAIDs[0].Version != "" {
			trackParam.CAID = typeconv.ToPointer(device.CAIDs[0].Caid)
			trackParam.CAIDVersion = typeconv.ToPointer(device.CAIDs[0].Version)
		}
		if len(device.CAIDs) > 1 && device.CAIDs[1].Caid != "" && device.CAIDs[1].Version != "" {
			trackParam.CAID2 = typeconv.ToPointer(device.CAIDs[1].Caid)
			trackParam.CAID2Version = typeconv.ToPointer(device.CAIDs[1].Version)
		}
	}
	return &TrackReplace{
		requestCtx: requestCtx,
		user:       user,
		param:      trackParam,
	}
}

func (tr *TrackReplace) ReplaceThirdUrls(urls []string) []string {
	for index, url := range urls {
		if url == "" {
			continue
		}
		urls[index] = *tr.ReplaceThirdURL(&url)
	}
	return urls
}

func (tr *TrackReplace) ReplaceThirdURL(url *string) *string {
	if url == nil || *url == "" {
		return url
	}

	if tr.requestCtx.GetBizContext().PlatformType != modelContext.PlatformTypeIOS || len(tr.user.GetBizUser().DeviceInfo.CAIDs) == 0 {
		return url
	}
	return track.ExternalMacroTrack(url, tr.param)
}
