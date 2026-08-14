package caid

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"runtime/debug"
	"slices"
	"sort"
	"strconv"

	"git.in.zhihu.com/ad-engine/tower/maga/util/crypto/rsa"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"

	adxModel "git.in.zhihu.com/ad-engine/tower/maga/adx/model"
	modelUser "git.in.zhihu.com/ad-engine/tower/maga/model/user"
	"git.in.zhihu.com/ad-engine/tower/maga/util/json"
)

const (
	caidAPI = "http://caid.china-caa.org/v1.0/get"
	devID   = "10391"
	pubKey  = "-----BEGIN PUBLIC KEY-----\nMIGfMA0GCSqGSIb3DQEBAQUAA4GNADCBiQKBgQC/NEIIB5N6YOAso72s1dkHmyFG\nzueRHTDJwge0NxMJTB1ga8o75dq0z9PqubJ11wDe3nksWho40uFPErcyJARES7AM\nQCnEXH2Kw6SDeN+ejvWtlPLnIZRisEwCfmesfi0YPOciDF7oZdJgT/cdnEcG4zN5\niIBobNYs49R27OvK6QIDAQAB\n-----END PUBLIC KEY-----"
)

type Response struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    string `json:"data"`
}

func (c *CAID) getCaidFromAPI(ctx context.Context, key string, memberID int64, deviceData map[string]string, clientID string) {
	defer func() {
		if rec := recover(); rec != nil {
			log.Errorf(context.Background(), "getCaidFromAPI panic: %v %s", rec, debug.Stack())
		}
	}()
	data, err := c.generateData(deviceData)
	if err != nil {
		log.Errorf(ctx, "getCaidFromAPI generateData err: %s", err)
		return
	}
	res, err := c.HTTPClient.Post(ctx, caidAPI, bytes.NewBuffer(data), c.headers)
	if err != nil {
		log.Errorf(ctx, "caid api err: %s", err)
	}
	if len(res) == 0 {
		statsd.Increment(fmt.Sprintf(adxModel.CaidRequestMetricsBucket, "failed"))
		return
	}
	decryptedData, err := c.parse(res)
	if err != nil {
		statsd.Increment(fmt.Sprintf(adxModel.CaidRequestMetricsBucket, "parse_error"))
		log.Errorf(ctx, "caid parse err: %s", err)
		return
	}

	strUserID := strconv.FormatInt(memberID, 10)
	if slices.Contains(c.testUserIDs, strUserID) {
		log.Infof(ctx, "test user %s caid data: %s", strUserID, string(decryptedData))
	}

	items := c.getCaidItems(ctx, decryptedData)
	if len(items) > 0 {
		statsd.Increment(fmt.Sprintf(adxModel.CaidRequestMetricsBucket, "success"))
		c.writeCaid(ctx, key, c.contact(items), memberID, clientID)
	}
}

func (c *CAID) generateData(deviceData map[string]string) ([]byte, error) {
	encryptedDeviceInfo, err := c.encryptedDeviceInfo(deviceData)
	if err != nil {
		return nil, err
	}
	reqData := map[string]string{
		"dev_id":                devID,
		"encrypted_device_info": encryptedDeviceInfo,
	}
	data, _ := json.Marshal(reqData)
	return data, nil
}

func (c *CAID) encryptedDeviceInfo(deviceData map[string]string) (string, error) {
	data, _ := json.Marshal(deviceData)
	rsaData, err := rsa.RSAEncryptByPublicKey(c.publicKey, data)
	if err != nil {
		log.Errorf(context.Background(), "encryptedDeviceInfo err: %s", err)
		return "", err
	}
	return base64.StdEncoding.EncodeToString(rsaData), nil
}

func (c *CAID) parse(data []byte) ([]byte, error) {
	res := &Response{}
	err := json.Unmarshal(data, res)
	if err != nil {
		return nil, err
	}
	if res.Code != 0 {
		return nil, fmt.Errorf("caid res code %d, msg: %s", res.Code, res.Message)
	}
	return c.decrypt(res.Data)
}

func (c *CAID) decrypt(res string) ([]byte, error) {
	data, err := base64.StdEncoding.DecodeString(res)
	if err != nil {
		return nil, err
	}
	return rsa.RSADecryptByPublicKey(c.publicKey, data)
}

func (c *CAID) getCaidItems(ctx context.Context, data []byte) []*modelUser.CaidInfo {
	if len(data) == 0 {
		return nil
	}
	var items []*modelUser.CaidInfo
	if err := json.Unmarshal(data, &items); err != nil {
		log.Errorf(ctx, "getcommon.CaidItems Unmarshal data: %s, err: %s", string(data), err)
		return nil
	}

	sort.Slice(items, func(i, j int) bool {
		return items[i].Version > items[j].Version
	})
	return items
}

func (c *CAID) writeCaid(ctx context.Context, key, value string, memberID int64, clientID string) {
	c.Redis.SetEX(ctx, key, value, expirationTime)

	if memberID != 0 {
		c.Redis.SetEX(ctx, fmt.Sprintf("caid:user:%d", memberID), value, expirationTime)
	}
	if clientID != "" {
		c.Redis.SetEX(ctx, fmt.Sprintf("caid:client_id:%s", clientID), value, expirationTime)
	}
}

func (c *CAID) contact(items []*modelUser.CaidInfo) string {
	var buf bytes.Buffer
	for _, item := range items {
		if buf.Len() > 0 {
			buf.WriteString("|")
		}
		buf.WriteString(item.String())
	}
	return buf.String()
}
