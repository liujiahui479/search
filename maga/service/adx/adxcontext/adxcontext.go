package adxcontext

import (
	"context"
	"strconv"
	"strings"

	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_thrift/assigner_thrift"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_thrift/assigner_thrift/adzone"

	adxModel "git.in.zhihu.com/ad-engine/tower/maga/adx/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/launch"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/third"
	"git.in.zhihu.com/ad-engine/tower/maga/service/adx/parse"
)

func NewAdxContext(request *assigner_thrift.Request) *adxModel.Context {
	return &adxModel.Context{
		TurnID:            request.TurnID,
		SubjectID:         request.SubjectID,
		SkuID:             request.SkuID,
		ZVideoID:          request.ZvideoID,
		ZhihuDealID:       request.GetZhihuDealID(),
		IsAsync:           request.GetIsAsync(),
		LogRequest:        request.LogRequest,
		FlowType:          request.GetFlowType(),
		AdSize:            request.Size,
		AdIDs:             request.GetAdIds(),
		LaunchCostType:    request.LaunchCostType,
		LaunchScheduleID:  request.LaunchScheduleID,
		VideoNum:          request.VideoNum,
		ZMSessionID:       request.ZmSessionID,
		IsRecommend:       request.IsRecommend,
		MediaType:         request.GetMediaType(),
		NonFullSize:       request.NonFullSize,
		StartIndex:        request.GetStartIndex(),
		AdPreview:         request.GetAdPreview(),
		IsBiddingZone:     isBidingZone(request.GetAdZoneID()),
		LaunchSetting:     launchSetting(request),
		Extension:         parse.ClientABParamExtension(request),
		Upstreams:         make([][]string, 0),
		ThirdRecallers:    make([]*third.ThirdRecaller, 0),
		SafeDeliverInfo:   adxModel.NewSafeRequestLog(),
		FeedUserInfo:      request.GetFeedUserInfo(),
		UserProfile:       request.GetUserProfile(),
		FeedContextInfo:   request.GetFeedContextInfo(),
		BlackList:         request.GetBlackList(),
		RfdcmFrequency:    request.GetRfdcmFrequency(),
		SDKSceneCode:      request.GetSdkSceneCode(),
		GuardiansParam:    guardians(request, request.Info),
		LastExposeRecords: request.LastExposeRecords,
		TopStoryExp:       isExpFeedZone(request),
		Source:            request.GetSource(),
		Zone:              request.GetZone(),
	}
}

func isExpFeedZone(request *assigner_thrift.Request) bool {
	exp := request.Info["ad_change"]
	if exp != "1" && exp != "3" {
		return false
	}
	switch int64(request.AdZoneID) {
	case modelZone.AdZoneAppFeed, modelZone.AdZoneFeed:
		switch request.GetZone() {
		case assigner_thrift.Zone_TS6, assigner_thrift.Zone_TSPC, assigner_thrift.Zone_TSM:
			return true
		}
	}
	return false
}

func isBidingZone(zoneID adzone.AdZoneID) bool {
	switch zoneID {
	case adzone.AdZoneID_ADZONE_WEB_FEED, adzone.AdZoneID_ADZONE_APP_FEED:
		return true
	case adzone.AdZoneID_ADZONE_APP_QUESTION_FEED:
		return true
	case adzone.AdZoneID_ADZONE_APP_SEARCH_PAGE:
		return true
	case adzone.AdZoneID_ADZONE_APP_SHORT_CONTAINER_ANSWER, adzone.AdZoneID_ADZONE_APP_SHORT_CONTAINER_ARTICLE:
		return true
	case adzone.AdZoneID_ADZONE_ZHIMENG_FEED:
		return true
	case adzone.AdZoneID_ADZONE_APP_COMMENTS_CARD:
		return true
	case adzone.AdZoneID_ADZONE_APP_FOLLOW_FEED:
		return true
	}
	return false
}

func launchSetting(request *assigner_thrift.Request) *launch.LaunchSetting {
	if request.AdZoneID != adzone.AdZoneID_ADZONE_APP_SLIDE_LAUNCH && request.AdZoneID != adzone.AdZoneID_ADZONE_APP_LAUNCH {
		return nil
	}
	ls := &launch.LaunchSetting{
		Size:     nil,
		HalfSize: nil,
	}

	if request.Size != nil {
		w, h, _ := parseSize(request.GetSize())
		ls.Size = &launch.Size{Width: w, Height: h}
		ls.HalfSize = &launch.Size{Width: w}
	}

	if request.NonFullSize != nil {
		w, h, _ := parseSize(request.GetNonFullSize())
		ls.HalfSize = &launch.Size{Width: w, Height: h}
	}
	return ls
}

func parseSize(size string) (w int64, h int64, err error) {
	parts := strings.Split(size, "*")
	if len(parts) != 2 {
		return
	}

	if len(parts[0]) > 0 {
		w, err = strconv.ParseInt(parts[0], 10, 64)
		if err != nil {
			log.Infof(context.Background(), "ParseSize error: %s", size)
		}
	}
	if len(parts[1]) > 0 {
		h, err = strconv.ParseInt(parts[1], 10, 64)

		if err != nil {
			log.Infof(context.Background(), "ParseSize error: %s", size)
		}
	}
	return
}

func guardians(request *assigner_thrift.Request, headers map[string]string) map[string]string {
	param := make(map[string]string)

	lowerReqInfo := make(map[string]string, len(headers))
	for k, v := range headers {
		lowerReqInfo[strings.ToLower(k)] = v
	}
	encryptVersion := lowerReqInfo["x-zse-93"]
	if encryptVersion == "" {
		encryptVersion = lowerReqInfo["x-zse-83"]
	}
	deviceId := lowerReqInfo["x-udid"]
	if deviceId == "" {
		deviceId = lowerReqInfo["d_c0"]
	}

	param = map[string]string{
		"smDeviceId":     lowerReqInfo["x-ms-id"],
		"runtimeId":      lowerReqInfo["x-zst-r"],
		"deviceId":       deviceId,
		"sdid":           lowerReqInfo["x-sdid"],
		"encryptVersion": encryptVersion,
		"pkg":            lowerReqInfo["x-app-bundleid"],
	}
	return param
}
