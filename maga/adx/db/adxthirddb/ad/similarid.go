package ad

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_thrift/assigner_thrift/adzone"

	adxItem "git.in.zhihu.com/ad-engine/tower/maga/adx/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxorder"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/util/byteconv"
	"git.in.zhihu.com/ad-engine/tower/maga/util/crypto"
	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"
)

type pipGetInfo struct {
	result   *redis.StringCmd
	redisKey string
}

type similarCreative struct {
	Title          string
	Description    string
	AppPackageName string
	LandingURL     string
	Image          string
	DeeplinkURL    string
}

func (a *Ad) getSimilarID(creative *adxItem.Creative, zoneID adzone.AdZoneID, order *adxorder.AdxOrder) *string {
	if zoneID != modelZone.AdZoneAppFeed && zoneID != modelZone.AdZoneAppFollowFeed {
		return nil
	}
	if order.GetSaleType() != adxorder.SaleTypeRTB {
		return nil
	}
	param := &similarCreative{
		Title:          creative.GetTitle(),
		Description:    creative.GetDescription(),
		AppPackageName: creative.GetPackageName(),
		LandingURL:     creative.LandingURL,
		Image:          creative.GetImage(),
		DeeplinkURL:    creative.GetDeepURL(),
	}
	return a.genSimilarID(param)
}

func (a *Ad) genSimilarID(audit *similarCreative) *string {
	if audit == nil {
		return nil
	}
	whiteSimilar := typeconv.ToPointer("1")
	titlesWhiteList := []string{"京东", "淘宝", "天猫", "1688", "阿里巴巴"}
	for _, title := range titlesWhiteList {
		if title != "" && strings.Contains(audit.Title, title) {
			return whiteSimilar
		}
	}
	packageNameWhiteList := []string{"com.jingdong.app.mall", "com.taobao.taobao", "com.360buy.jdmobile", "com.alibaba.wireless", "com.taobao.taobao4iphone", "com.taobao.tmall", "com.tmall.wireless"}
	for _, pkgName := range packageNameWhiteList {
		if audit.AppPackageName != "" && strings.Contains(audit.AppPackageName, pkgName) {
			return whiteSimilar
		}
	}
	linkWhiteList := []string{
		"openapp.jdmobile://",
		"tbopen://",
		"openjd://",
		"tmall://",
		"wireless1688://",
		"https://ccc-x.jd.com",
		"https://click.tanx.com",
		"https://alpha.alicdn.com",
		"http://ud.click.taobao.com",
		"https://img1.360buyimg.com",
		"https://img-x.jd.com",
		"https://qh-material.taobao.com",
		"https://union-click.jd.com",
		"https://skclick.jd.com",
		"https://s.click.taobao.com",
		"https://pages-fast.m.taobao.com",
		"https://pages.tmall.com",
		"https://mindx.1688.com",
		"https://market.m.taobao.com",
		"https://detail.1688.com",
		"https://ace.tb.cn",
		"https://linkst.m.jd.com",
		"https://mindx.1688.com",
		"https://mobile.tmall.com",
		"https://search.1688.com",
		"https://tfc.alimama.com",
		"https://ulk.alimama.com",
	}

	for _, link := range linkWhiteList {
		if audit.LandingURL != "" && strings.Contains(audit.LandingURL, link) {
			return whiteSimilar
		}
		if audit.Image != "" && strings.Contains(audit.Image, link) {
			return whiteSimilar
		}
		if audit.DeeplinkURL != "" && strings.Contains(audit.DeeplinkURL, link) {
			return whiteSimilar
		}
	}
	redisKeys := make([]*pipGetInfo, 0)
	if audit.AppPackageName != "" {
		if key := crypto.MD5(byteconv.StringToBytes(audit.AppPackageName)); key != "" {
			redisKeys = append(redisKeys, &pipGetInfo{redisKey: key})
		}
	}
	if audit.Title != "" {
		if key := crypto.MD5(byteconv.StringToBytes(audit.Title)); key != "" {
			redisKeys = append(redisKeys, &pipGetInfo{redisKey: key})
		}
	}
	if audit.Description != "" {
		if key := crypto.MD5(byteconv.StringToBytes(audit.Description)); key != "" {
			redisKeys = append(redisKeys, &pipGetInfo{redisKey: key})
		}
	}
	if audit.Image != "" {
		if key := crypto.MD5(byteconv.StringToBytes(audit.Image)); key != "" {
			redisKeys = append(redisKeys, &pipGetInfo{redisKey: key})
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Millisecond*20)
	defer cancel()

	if len(redisKeys) == 0 {
		return nil
	}
	newSimilarID := strconv.FormatInt(time.Now().UnixNano(), 10)
	for _, pipInfo := range redisKeys {
		redisKey := fmt.Sprintf("third_similar_id_%s", pipInfo.redisKey)
		_, _ = a.adxCreativeClusterRedis.Pipelined(ctx, func(pipe redis.Pipeliner) error {
			pipInfo.result = pipe.Get(ctx, redisKey)
			return nil
		})
		similarID, err := pipInfo.result.Result()
		if errors.Is(err, redis.Nil) {
			go func() {
				a.adxCreativeClusterRedis.Set(context.Background(), redisKey, newSimilarID, time.Hour*24*7)
			}()
			continue
		}
		if err != nil {
			log.Errorf(ctx, "adxClusterRedis pipelined error %v", err)
			continue
		}
		if similarID != "" {
			a.adxCreativeClusterRedis.Expire(context.Background(), redisKey, time.Hour*24*7)
			return typeconv.ToPointer(similarID)
		}
	}
	return typeconv.ToPointer(newSimilarID)
}
