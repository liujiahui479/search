package encryptor

import (
	"context"
	"encoding/base64"
	"strconv"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/cafe/config"

	"git.in.zhihu.com/ad-engine/tower/maga/util/byteconv"
	"git.in.zhihu.com/ad-engine/tower/maga/util/crypto/aes"
)

type PDDEncrypt struct {
	key       []byte
	blockSize int
	tool      *aes.AESECB
}

func (pdd *PDDEncrypt) ThirdEncryptPrice(price int64) string {
	encryptData, err := pdd.tool.Encrypt(byteconv.StringToBytes(strconv.FormatInt(price, 10)))
	if err != nil {
		log.Errorf(context.Background(), "pdd encrypt price error: %s", err)
		return ""
	}
	return base64.StdEncoding.EncodeToString(encryptData)
}

func NewPDDEncrypt() ThirdEncryptor {
	key := config.GetString("pdd_decrypt_key", "")
	if key == "" {
		log.Errorf(context.Background(), "pdd decrypt key is empty")
		return nil
	}
	return &PDDEncrypt{
		tool: aes.NewAESECB(byteconv.StringToBytes(key), 32),
	}
}
