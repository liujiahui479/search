package ad

import (
	"fmt"
	"math/rand"
	"strings"

	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/one-rpc-go/grpc-dream-albert/albert"

	adxModel "git.in.zhihu.com/ad-engine/tower/maga/adx/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxdsp"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/third"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
)

const (
	MacroSessionID = "__REQUESTID__"
	MacroIDFA      = "__IDFA__"
	MacroOAID      = "__OAID__"
	MacroIMEI      = "__IMEI__"
)

func (a *Ad) constructViewTracks(viewTracks []string, encryptor func(price int64) string, isTTDPDSale bool, orderPrice int64) []string {
	results := make([]string, 0, len(viewTracks))
	for _, view := range viewTracks {
		results = append(results, a.replaceTTDPDPrice(view, encryptor, isTTDPDSale, orderPrice))
	}
	return results
}

func (a *Ad) replaceTTDPDPrice(url string, encryptor func(price int64) string, isTTDPDSale bool, orderPrice int64) string {
	if !isTTDPDSale || url == "" {
		return url
	}
	return strings.ReplaceAll(url, adxModel.MacroThirdInnerWinPriceURL, encryptor(orderPrice))
}

func (a *Ad) replaceLossURL(encryptor func(price int64) string, url string, bidPrice, dspID int64) string {
	if url == "" || bidPrice == 0 {
		return url
	}
	if encryptor == nil {
		statsd.Increment(fmt.Sprintf("ad-assigner-tower.bid.win_price.%d.third_encrypt_loss.empty", dspID))
	}
	cute := rand.Int63n(198) + 101
	url = strings.ReplaceAll(url, adxModel.MacroThirdInnerWinPriceURL, encryptor(cute*bidPrice/100))
	if dspID == adxdsp.DspIDYouLianghui {
		url = strings.ReplaceAll(url, "__AUCTION_LOSS__", "1")
	}
	return url
}

func (a *Ad) constructExtraConversionTracks(bid *albert.Bid) map[string][]string {
	if len(bid.GetConversions()) == 0 {
		return nil
	}
	conversions := make(map[string][]string, len(bid.GetConversions()))
	for _, conversion := range bid.GetConversions() {
		if len(conversion.GetUrls()) == 0 {
			continue
		}
		event := a.getExtraConversionEvent(conversion.GetEventType())
		if event == "" {
			continue
		}
		conversions[event] = conversion.GetUrls()
	}
	return conversions
}

func (a *Ad) getExtraConversionEvent(eventType albert.EventType) string {
	switch eventType {
	case albert.EventType_EVENT_TYPE_PLAY_AUTO:
		return third.VideoAutoPlay
	case albert.EventType_EVENT_TYPE_PLAY_START:
		return third.VideoClickPlay
	case albert.EventType_EVENT_TYPE_PLAY_PAUSE:
		return third.VideoPause
	case albert.EventType_EVENT_TYPE_PLAY_RESTART:
		return third.VideoReplay
	case albert.EventType_EVENT_TYPE_PLAY_FIRST_QUARTILE:
		return third.VideoPlay25
	case albert.EventType_EVENT_TYPE_PLAY_MIDPOINT:
		return third.VideoPlay50
	case albert.EventType_EVENT_TYPE_PLAY_THIRD_QUARTILE:
		return third.VideoPlay75
	case albert.EventType_EVENT_TYPE_PLAY_COMPLETE:
		return third.VideoPlay100
	case albert.EventType_EVENT_TYPE_DOWNLOAD_START:
		return third.StartDownload
	case albert.EventType_EVENT_TYPE_DOWNLOAD_COMPLETE:
		return third.FinishDownload
	case albert.EventType_EVENT_TYPE_INSTALL_COMPLETE:
		return third.FinishInstall
	case albert.EventType_EVENT_TYPE_DOWNLOAD_PAUSE:
		return third.SusDownload
	case albert.EventType_EVENT_TYPE_DOWNLOAD_CONTINUE:
		return third.ContinueDownload
	case albert.EventType_EVENT_TYPE_DOWNLOAD_DELETE:
		return third.DeleteDownload
	case albert.EventType_EVENT_TYPE_APP_ACTIVE:
		return third.OpenAPP
	case albert.EventType_EVENT_TYPE_INSTALL_START:
		return third.StartInstall
	case albert.EventType_EVENT_TYPE_DEEPLINK_ATTEMPT:
		return third.DPInvoke
	case albert.EventType_EVENT_TYPE_DEEPLINK_INSTALLED:
		return third.DPInstalled
	case albert.EventType_EVENT_TYPE_DEEPLINK_FAIL:
		return third.DPFailed
	case albert.EventType_EVENT_TYPE_DEEPLINK_UNINSTALLED:
		return third.DPDetected
	case albert.EventType_EVENT_TYPE_DEEPLINK_SUCCESS:
		return third.DPSuccess
	default:
		return ""
	}
}

func (a *Ad) replaceDevice(requestCtx *model.FrameRequestContext, user *model.FrameUser, tracks []string) []string {
	reqID := requestCtx.GetCommonContext().RequestId()
	device := user.GetBizUser().DeviceInfo
	for index, track := range tracks {
		tmp := strings.ReplaceAll(track, MacroSessionID, reqID)
		if device.IDFA != "" {
			tmp = strings.ReplaceAll(tmp, MacroIDFA, device.IDFA)
		}
		if device.OAID != "" {
			tmp = strings.ReplaceAll(tmp, MacroOAID, device.OAID)
		}
		if device.IMEIMd5 != "" {
			tmp = strings.ReplaceAll(tmp, MacroIMEI, device.IMEIMd5)
		}
		tracks[index] = tmp
	}
	return tracks
}

func (a *Ad) extraHandle(requestCtx *model.FrameRequestContext, user *model.FrameUser, item *adxModel.Item) {
	item.ViewTracks = a.replaceDevice(requestCtx, user, item.ViewTracks)
	item.ImpressionTracks = a.replaceDevice(requestCtx, user, item.ImpressionTracks)
	item.ClickTracks = a.replaceDevice(requestCtx, user, item.ClickTracks)
	for _, creative := range item.Creatives {
		if creative.LandingURL != "" {
			creative.LandingURL = a.replaceDevice(requestCtx, user, []string{creative.LandingURL})[0]
		}
	}
}
