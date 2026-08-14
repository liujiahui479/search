package caid

import (
	"bytes"
	"context"
	"crypto/rsa"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/go/cafe/config"

	adxModel "git.in.zhihu.com/ad-engine/tower/maga/adx/model"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/user"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelUser "git.in.zhihu.com/ad-engine/tower/maga/model/user"
	"git.in.zhihu.com/ad-engine/tower/maga/util/byteconv"
	"git.in.zhihu.com/ad-engine/tower/maga/util/crypto"
	magaRsa "git.in.zhihu.com/ad-engine/tower/maga/util/crypto/rsa"
	"git.in.zhihu.com/ad-engine/tower/maga/util/httpclient"
)

const expirationTime = time.Second * 259200

const ttl = 172800

// @TYPE: user
type CAID struct {
	*user.Logger

	Redis      redis.Client       `inject:"redis"`
	HTTPClient *httpclient.Client `inject:"http"`

	headers  map[string]string
	caidKeys []string

	publicKey *rsa.PublicKey

	testUserIDs []string
}

func (c *CAID) InitLogic(name string, cfg map[string]string) (any, error) {
	c.Logger = user.NewLogger(name, cfg)
	c.LogFunc = c.CAID
	c.caidKeys = []string{"bootTimeInSec", "countryCode", "language", "systemVersion", "machine", "memory", "disk", "sysFileTime", "model", "timeZone", "deviceInitTime"}
	c.headers = map[string]string{
		"Content-Type":  "application/json",
		"cache-control": "no-cache",
	}
	publicKey, err := magaRsa.GetPubKeyFromPem(byteconv.StringToBytes(pubKey))
	c.publicKey = publicKey
	c.testUserIDs = config.GetStringArray("caid_test_user_ids", ",", []string{})
	return c, err
}

func (c *CAID) CAID(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {
	if requestCtx.GetBizContext().PlatformType != modelContext.PlatformTypeIOS {
		return nil
	}
	userDevice := user.GetBizUser().DeviceInfo
	if userDevice == nil {
		return nil
	}
	deviceInfo := map[string]string{
		"bootTimeInSec":  userDevice.BootTime,
		"countryCode":    userDevice.CountryCode,
		"language":       userDevice.Language,
		"systemVersion":  userDevice.OsVersion,
		"machine":        userDevice.Machine,
		"memory":         userDevice.Memory,
		"disk":           userDevice.Disk,
		"sysFileTime":    userDevice.SysFileTime,
		"model":          userDevice.HardwareModel,
		"timeZone":       userDevice.TimeZone,
		"deviceInitTime": userDevice.DeviceInitTime,
	}
	strUserID := strconv.FormatInt(user.MemberId(), 10)
	if slices.Contains(c.testUserIDs, strUserID) {
		logMsg := fmt.Sprintf("userID:%s, deviceInitTime :%s", strUserID, userDevice.DeviceInitTime)
		for k, v := range deviceInfo {
			logMsg += fmt.Sprintf("%s: %s, ", k, v)
		}
		log.Warnf(ctx, "CAID test user: %s", logMsg)
	}
	checkStatus := c.checkDevice(deviceInfo, requestCtx.GetBizContext().ZoneID)
	if userDevice.DeviceInitTime == "" || userDevice.DeviceInitTime == "(null)" {
		statsd.Increment(fmt.Sprintf(adxModel.CaidCheckMetricsBucket, "deviceInitTime", requestCtx.GetBizContext().ZoneID))
		if requestCtx.GetBizContext().ClientVersion != "" {
			statsd.Increment(fmt.Sprintf("ad-assigner-tower.caid_init_time.version.%d.%s.count", requestCtx.GetBizContext().ZoneID, strings.ReplaceAll(requestCtx.GetBizContext().ClientVersion, ".", "_")))
		}
	}
	deviceKey := c.generateDeviceKey(deviceInfo)
	res, err := c.getCaidFromRedis(ctx, deviceKey, checkStatus, user.MemberId(), user.ClientId(), requestCtx.GetBizContext().ZoneID)

	caids := c.parseCaid(res)
	if len(caids) > 0 {
		userDevice.CAIDs = caids
		headers := requestCtx.GetBizContext().Headers
		for i, item := range userDevice.CAIDs {
			if i == 0 {
				headers["CAID1"] = item.Caid
				headers["CAID_VERSION1"] = item.Version
				headers["CAID"] = item.Caid
				headers["CAID_VERSION"] = item.Version
			} else if i == 1 {
				headers["CAID2"] = item.Caid
				headers["CAID_VERSION2"] = item.Version
			}
		}
	}
	if !checkStatus {
		return nil
	}
	if errors.Is(redis.Nil, err) {
		ctx = context.Background()
		go c.getCaidFromAPI(ctx, deviceKey, user.MemberId(), deviceInfo, user.ClientId())
		return nil
	}
	go func() {
		ctx = context.Background()
		if c.ttl(ctx, deviceKey) >= ttl {
			return
		}
		c.getCaidFromAPI(ctx, deviceKey, user.MemberId(), deviceInfo, user.ClientId())
	}()
	return nil
}

func (c *CAID) checkDevice(deviceInfo map[string]string, zoneID int64) bool {
	isValid := true
	for k, v := range deviceInfo {
		if k == "deviceInitTime" {
			continue
		}
		if v == "" || v == "(null)" {
			statsd.Increment(fmt.Sprintf(adxModel.CaidCheckMetricsBucket, k, zoneID))
			isValid = false
		}
	}
	return isValid
}

func (c *CAID) generateDeviceKey(deviceInfo map[string]string) string {
	var buf bytes.Buffer
	for _, key := range c.caidKeys {
		buf.WriteString(deviceInfo[key])
	}
	return fmt.Sprintf("caid2:%s", crypto.MD5(buf.Bytes()))
}

func (c *CAID) getCaidFromRedis(ctx context.Context, key string, checkStatus bool, memberID int64, clientID string, zoneID int64) (string, error) {
	var wg sync.WaitGroup
	var resByUser, resByParam, resByClient string
	var err error
	if checkStatus {
		wg.Add(1)
		go func() {
			defer wg.Done()
			resByParam, err = c.getByRedis(ctx, key)
		}()
	}
	if memberID > 0 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			resByUser, _ = c.getByRedis(ctx, fmt.Sprintf("caid:user:%d", memberID))
		}()
	}
	if clientID != "" {
		wg.Add(1)
		go func() {
			defer wg.Done()
			resByClient, _ = c.getByRedis(ctx, fmt.Sprintf("caid:client_id:%s", clientID))
		}()
	}
	wg.Wait()
	if resByClient != "" {
		statsd.Increment(fmt.Sprintf("ad-assigner-tower.caid_cache.%s.%d.count", "client_id", zoneID))
		return resByClient, err
	}
	if resByParam != "" {
		statsd.Increment(fmt.Sprintf("ad-assigner-tower.caid_cache.%s.%d.count", "device_key", zoneID))
		return resByParam, err
	}
	if resByUser != "" {
		statsd.Increment(fmt.Sprintf("ad-assigner-tower.caid_cache.%s.%d.count", "member_id", zoneID))
	}
	return resByUser, err
}

func (c *CAID) getByRedis(ctx context.Context, key string) (string, error) {
	return c.Redis.Get(ctx, key).Result()
}

func (c *CAID) ttl(ctx context.Context, key string) int64 {
	res, _ := c.Redis.TTL(ctx, key).Result()
	return int64(res)
}

func (c *CAID) parseCaid(s string) []*modelUser.CaidInfo {
	if s == "" {
		return nil
	}
	pairs := strings.Split(s, "|")
	ret := make([]*modelUser.CaidInfo, 0, len(pairs))
	for _, pair := range pairs {
		item := c.toCaidItem(pair)
		if item == nil {
			continue
		}
		ret = append(ret, item)
	}
	return ret
}

func (c *CAID) toCaidItem(s string) *modelUser.CaidInfo {
	v := strings.Split(s, "_")
	if len(v) != 2 {
		return nil
	}
	return &modelUser.CaidInfo{
		Caid:    v[0],
		Version: v[1],
	}
}
