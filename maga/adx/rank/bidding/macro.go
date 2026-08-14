package bidding

import (
	"context"
	"encoding/base64"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"

	adxItem "git.in.zhihu.com/ad-engine/tower/maga/adx/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxorder"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/tracklog"
	"git.in.zhihu.com/ad-engine/tower/maga/util/byteconv"
	"git.in.zhihu.com/ad-engine/tower/maga/util/crypto/rtb"
	"git.in.zhihu.com/ad-engine/tower/maga/util/crypto/xor"
	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"
)

func (b *Bidding) xorEncryptInt64(i64 int64) (string, error) {
	str := strconv.FormatInt(i64, 10)
	if res, err := xor.XorEncrypt(byteconv.StringToBytes(str)); err == nil {
		return base64.URLEncoding.EncodeToString(res), nil
	} else {
		return "", fmt.Errorf("XorEncryptInt64, int64: %d, err:%w ", i64, err)
	}
}

func (b *Bidding) replaceWinnerMacro(ctx context.Context, item *adxItem.Item, winPrice int64) (*adxItem.Item, error) {
	var thirdPrice, zhiHuPrice string
	if item.ThirdEncryptPrice != nil {
		thirdPrice = item.ThirdEncryptPrice(winPrice)
	}
	ekey, ikey := item.AdxDsp.GetEncryptKeyAndCRC()
	price, err := util.EncryptPrice(ekey, ikey, winPrice)
	if err != nil {
		return item, err
	}
	zhiHuPrice, err = b.xorEncryptInt64(winPrice)
	if err != nil {
		return item, err
	}

	if item.AdxOrder.GetSaleType() == adxorder.SaleTypeRTB {
		var dealID int64
		if item.AdxOrder != nil {
			dealID = item.AdxOrder.DealID
		}
		if item.ThirdEncryptPrice == nil {
			statsd.Increment(fmt.Sprintf("ad-assigner-tower.bid.win_price.%d.third_encrypt.empty", dealID))
		}
		if thirdPrice == "" {
			statsd.Increment(fmt.Sprintf("ad-assigner-tower.bid.win_price.%d.third_price.empty", dealID))
		}
		if zhiHuPrice == "" {
			statsd.Increment(fmt.Sprintf("ad-assigner-tower.bid.win_price.%d.zhihu_price.empty", dealID))
		}
		if winPrice == 0 {
			statsd.Increment(fmt.Sprintf("ad-assigner-tower.bid.win_price.%d.win_price.empty", dealID))
		}
	}

	for index, deliverXTrack := range item.HTTPDeliverXTracks {
		item.HTTPDeliverXTracks[index] = strings.ReplaceAll(deliverXTrack, adxItem.MacroInnerWinPriceURL, strconv.FormatInt(winPrice, 10))
	}

	if item.WinNoticeURL != nil && typeconv.ToValue(item.WinNoticeURL) != "" {
		winNotice := b.replaceWinNotice(typeconv.ToValue(item.WinNoticeURL), price, thirdPrice)
		item.WinNoticeURL = typeconv.ToPointer(winNotice)
		item.HTTPDeliverXTracks = b.replaceDeliverXTracks(ctx, item.HTTPDeliverXTracks, winNotice, item.AdxDsp.Name)
	}
	item.ImpressionTracks = b.replaceTracks(item.ImpressionTracks, price, zhiHuPrice, thirdPrice)
	item.ViewTracks = b.replaceTracks(item.ViewTracks, price, zhiHuPrice, thirdPrice)
	item.ClickTracks = b.replaceTracks(item.ClickTracks, price, zhiHuPrice, thirdPrice)
	for _, creative := range item.Creatives {
		if creative.LandingURL == "" {
			continue
		}
		creative.LandingURL = strings.ReplaceAll(creative.LandingURL, adxItem.MacroThirdInnerWinPriceURL, thirdPrice)
	}

	for _, newAd := range item.NewAd.GetAdsV2() {
		newAd.ImpressionTracks = b.replaceTracks(newAd.ImpressionTracks, price, zhiHuPrice, thirdPrice)
		newAd.ViewTracks = b.replaceTracks(newAd.ViewTracks, price, zhiHuPrice, thirdPrice)
		newAd.ClickTracks = b.replaceTracks(newAd.ClickTracks, price, zhiHuPrice, thirdPrice)
		newAd.ConversionTracks = b.replaceTracks(newAd.ConversionTracks, price, zhiHuPrice, thirdPrice)
		for _, creative := range newAd.Creatives {
			if creative.Asset == nil || creative.Asset.LandingURL == "" {
				continue
			}
			creative.Asset.LandingURL = strings.ReplaceAll(creative.Asset.LandingURL, adxItem.MacroThirdInnerWinPriceURL, thirdPrice)
		}
	}
	for key, val := range item.ExtraConversionTracks {
		item.ExtraConversionTracks[key] = b.replaceThird(val, thirdPrice)
	}
	return item, nil
}

func (b *Bidding) replaceWinNotice(winNotice string, price string, thirdEncryptPrice string) string {
	u := strings.ReplaceAll(winNotice, adxItem.MacroAuctionPriceURLSafe, price)
	return strings.ReplaceAll(u, adxItem.MacroThirdInnerWinPriceURL, thirdEncryptPrice)
}

func (b *Bidding) replaceDeliverXTracks(ctx context.Context, tracks []string, winNoticeURL string, dspName string) []string {
	if winNoticeURL == "" {
		return tracks
	}
	for index, track := range tracks {
		if !strings.Contains(track, tracklog.TrackURLAdxDeliverX) {
			tracks[index] = track
			continue
		}
		notice, err := url.Parse(track)
		if err != nil {
			tracks[index] = track
			log.Errorf(ctx, "ReplaceDeliverTracks parse url error: %s %s", err, track)
			continue
		}
		query := notice.Query()
		query.Set("us", winNoticeURL)
		if dspName != "" {
			query.Set("dn", dspName)
		}
		notice.RawQuery = query.Encode()
		tracks[index] = notice.String()
	}
	return tracks
}

func (b *Bidding) replaceTracks(tracks []string, price, zhiHuPrice, thirdPrice string) []string {
	for index, track := range tracks {
		tmp := strings.ReplaceAll(track, adxItem.MacroAuctionPriceURLSafe, price)
		tmp = strings.ReplaceAll(tmp, adxItem.MacroInnerWinPriceURL, zhiHuPrice)
		tracks[index] = strings.ReplaceAll(tmp, adxItem.MacroThirdInnerWinPriceURL, thirdPrice)
	}
	return tracks
}
func (b *Bidding) replaceThird(tracks []string, thirdPrice string) []string {
	for index, track := range tracks {
		tracks[index] = strings.ReplaceAll(track, adxItem.MacroThirdInnerWinPriceURL, thirdPrice)
	}
	return tracks
}
