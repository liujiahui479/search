package encryptor

import (
	"context"
	"encoding/base64"
	"net/url"
	"strconv"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/cafe/config"

	"git.in.zhihu.com/ad-engine/tower/maga/util/byteconv"
	"git.in.zhihu.com/ad-engine/tower/maga/util/crypto/aes"
)

type KuaiShouEncrypt struct {
	aesECB *aes.AESECB
}

func (ks *KuaiShouEncrypt) ThirdEncryptPrice(price int64) string {
	encryptData, err := ks.aesECB.Encrypt(byteconv.StringToBytes(strconv.FormatInt(price, 10)))
	if err != nil {
		log.Errorf(context.Background(), "kuaishou encrypt price error: %s", err)
		return ""
	}
	return url.QueryEscape(base64.StdEncoding.EncodeToString(encryptData))
}

func NewKuaiShouEncrypt() ThirdEncryptor {

	return &KuaiShouEncrypt{
		aesECB: aes.NewAESECB([]byte(config.GetString("kuaishou_decrypt_key", "")), 128),
	}
}
